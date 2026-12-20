package hfsc

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	minTTL      = time.Minute
	leaseMax    = 5 * time.Minute
	sweepEvery  = 60 * time.Second
	runBatch    = 256
	lazyBatch   = 16
	journalKeep = 24 * time.Hour
	orphanGrace = 60 * time.Second
	deadGrace   = 10 * time.Minute
	defaultPart = int64(2 << 20)
	minPart     = int64(64 << 10)
	maxPart     = int64(8 << 20)
	retryAfter  = time.Second
	maxAudience = 256
	headBytes   = 4096
	maxEndpoint = 4096
	gib         = int64(1) << 30
	layoutVer   = "1"
	poolVideo   = "video"
	poolAudio   = "audio"
	poolImage   = "image"
	poolOther   = "other"
)

// DefaultPolicies returns the owner-ruled class defaults of section 6 (row
// P4). Consumers may tighten them, never loosen them.
func DefaultPolicies() []Policy {
	const day = 24 * time.Hour
	return []Policy{
		{ClassImage, []string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "image/heic"}, 50_000_000, time.Hour, day, 6 * time.Minute, 1 << 20, 1568},
		{ClassVideo, []string{"video/mp4", "video/webm"}, 2_000_000_000, time.Hour, day, 30 * time.Minute, 0, 0},
		{ClassAudio, []string{"audio/mpeg", "audio/wav", "audio/wave", "audio/x-wav", "audio/ogg", "audio/mp4"}, 200_000_000, time.Hour, day, 10 * time.Minute, 0, 0},
		{ClassDocument, []string{"application/pdf"}, 100_000_000, time.Hour, day, 6 * time.Minute, 0, 0},
		{ClassText, []string{"text/plain", "text/markdown", "text/csv"}, 100_000_000, time.Hour, day, 6 * time.Minute, 16 << 10, 0},
		{ClassJSON, []string{"application/json", "application/x-ndjson"}, 100_000_000, time.Hour, day, 6 * time.Minute, 16 << 10, 0},
		{ClassBinary, []string{"application/octet-stream"}, 100_000_000, time.Hour, day, 6 * time.Minute, 0, 0},
	}
}

// DefaultQuota returns the owner-ruled per-instance limits of section 5 (row
// P4).
func DefaultQuota() Quota {
	return Quota{
		Total: 8 * gib, Video: 4 * gib, Audio: gib, Image: 2 * gib, Other: gib, Staging: 4 * gib,
		PerAudiencePercent: 50, Objects: 10_000, Publications: 10_000, Journal: 10_000,
		FreeFloorBytes: gib, FreeFloorPercent: 5, ActiveUploads: 3, LeasesPerAudience: 4, LeasesTotal: 16,
	}
}

// mergePolicies applies overrides to the defaults; an override may only
// tighten its class.
func mergePolicies(overrides []Policy) (map[MediaClass]Policy, error) {
	out := map[MediaClass]Policy{}
	for _, p := range DefaultPolicies() {
		out[p.Class] = p
	}
	for _, o := range overrides {
		d, ok := out[o.Class]
		if !ok {
			return nil, fmt.Errorf("hfsc: policy for unknown class %q", o.Class)
		}
		if o.MaxSize <= 0 || o.MaxSize > d.MaxSize || o.TTL <= 0 || o.MaxTTL < o.TTL || o.MaxTTL > d.MaxTTL ||
			o.Deadline <= 0 || o.Deadline > d.Deadline || o.InlineMax < 0 || o.InlineMax > d.InlineMax ||
			o.InlineMaxEdge < 0 || o.InlineMaxEdge > d.InlineMaxEdge {
			return nil, fmt.Errorf("hfsc: policy for %q loosens the defaults", o.Class)
		}
		for _, t := range o.AllowTypes {
			if !slices.Contains(d.AllowTypes, t) {
				return nil, fmt.Errorf("hfsc: policy for %q allows a type the defaults do not", o.Class)
			}
		}
		out[o.Class] = o
	}
	return out, nil
}

func checkQuota(q Quota) error {
	if q.Total <= 0 || q.Video <= 0 || q.Audio <= 0 || q.Image <= 0 || q.Other <= 0 || q.Staging <= 0 ||
		q.PerAudiencePercent < 1 || q.PerAudiencePercent > 100 || q.Objects <= 0 || q.Publications <= 0 ||
		q.Journal <= 0 || q.FreeFloorBytes < 0 || q.FreeFloorPercent < 0 || q.FreeFloorPercent > 100 ||
		q.ActiveUploads <= 0 || q.LeasesPerAudience <= 0 || q.LeasesTotal <= 0 {
		return errors.New("hfsc: invalid quota")
	}
	return nil
}

// classOfType returns the class whose allowlist names mediaType.
func classOfType(policies []Policy, mediaType string) (MediaClass, bool) {
	for _, p := range policies {
		if slices.Contains(p.AllowTypes, mediaType) {
			return p.Class, true
		}
	}
	return "", false
}

func poolOf(c MediaClass) string {
	switch c {
	case ClassVideo:
		return poolVideo
	case ClassAudio:
		return poolAudio
	case ClassImage:
		return poolImage
	}
	return poolOther
}

func (q Quota) poolCap(pool string) int64 {
	switch pool {
	case poolVideo:
		return q.Video
	case poolAudio:
		return q.Audio
	case poolImage:
		return q.Image
	}
	return q.Other
}

// clampTTL applies the class default and the [1 minute, MaxTTL] bounds.
func clampTTL(p Policy, ttl time.Duration) time.Duration {
	if ttl == 0 {
		ttl = p.TTL
	}
	return min(max(ttl, minTTL), p.MaxTTL)
}

func maxTTLOf(policies map[MediaClass]Policy) time.Duration {
	var m time.Duration
	for _, p := range policies {
		m = max(m, p.MaxTTL)
	}
	return m
}
