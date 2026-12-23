// Package hfsc is the fleet's large-content engine: a content-addressed,
// TTL-bounded object store with publications (0044-MADR, sections 3 to 6).
//
// A Store owns one instance directory under a namespace root. Every file
// operation goes through an os.Root on that directory; objects are committed
// by the journaled protocol of section 4 and published under opaque random
// IDs; retention, quotas and lazy sweeping follow section 5, with the class
// defaults of section 6 (DefaultPolicies, DefaultQuota).
//
// A host supplies media checking through Options: a Validator reads the staged
// object through an io.ReaderAt and may refuse it with ErrNotMedia (reported as
// not_media), and a Deriver makes views that (*Store).Derive caches per digest
// and preset. Package media implements both; package httpsrc fetches URLs for
// ingest. NameFromOrigin derives a sanitized display name from a URL path or a
// Content-Disposition file name.
//
// Importing the package has no side effects. DefaultRoot reads the
// environment only when the host calls it.
package hfsc
