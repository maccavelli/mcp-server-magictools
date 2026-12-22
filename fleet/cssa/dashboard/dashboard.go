package dashboard

import (
	"encoding/json/jsontext"
	"fmt"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// Bounds of A.6 and section 11, and the choices the record leaves open.
const (
	MaxPanels        = 24  // A.6
	MaxDerived       = 24  // not stated by A.6; as many as panels
	MaxTitle         = 128 // A.6, bytes
	MaxDescription   = 512 // A.6, bytes
	MinWindowSeconds = 10  // section 11
	MaxWindowSeconds = 86400
	MaxQuantiles     = 5   // A.6
	MaxColumns       = 12  // A.6
	MaxRows          = 200 // A.6: a stateTable's and a logs panel's limit
	MaxGroupBy       = 3   // not stated by A.6
	// MaxPanelSeries bounds the groups a panel shows, counted over the
	// declared values of its groupBy dimensions (row B1's cardinality).
	MaxPanelSeries = 200
	// MaxCard bounds the explanatory card of an unsupported panel (row B3).
	MaxCard = 256
	// MaxFilterValue bounds a filter value, as an attribute string value.
	MaxFilterValue = 256
)

// The views a panel can have (A.6). Any other name is an unsupported panel.
const (
	ViewTimeseries = "timeseries"
	ViewStat       = "stat"
	ViewHistogram  = "histogram"
	ViewStateTable = "stateTable"
	ViewLogs       = "logs"
)

// The transforms of a timeseries or stat panel, and the derived expressions
// (A.6).
const (
	TransformValue    = "value"
	TransformRate     = "rate"
	TransformIncrease = "increase"
	ExprRatio         = "ratio"
	ExprErrorRate     = "errorRate"
	ExprAvailability  = "availability"
)

// Manifest is a validated dashboard manifest.
type Manifest struct {
	DashboardID string
	Title       string
	Panels      []Panel
	// Derived are the manifest's derived series, each defined once; a
	// panel that names one holds the same pointer (row B4).
	Derived []*Derived
}

// Panel is one panel. Exactly one of Series, Histogram, StateTable and Logs
// is set for a supported panel, by its View; an unsupported one has none and
// a Card instead (row B3).
type Panel struct {
	ID, Title, Description string
	View                   string
	Supported              bool
	// Card is an unsupported panel's explanation, at most MaxCard bytes. It
	// is text: a renderer passes it through Escape like any other.
	Card       string
	Series     *SeriesQuery // timeseries and stat
	Histogram  *HistogramQuery
	StateTable *StateTableQuery
	Logs       *LogsQuery
}

// SeriesQuery is a timeseries or stat panel's query: exactly one of Metric
// and Derived is set.
type SeriesQuery struct {
	Metric        cssa.DescriptorID
	Derived       *Derived
	Transform     string
	WindowSeconds int
	GroupBy       []string
	Filters       map[string]string
}

// HistogramQuery asks for merged quantiles of a histogram descriptor.
type HistogramQuery struct {
	Metric        cssa.DescriptorID
	Quantiles     []float64
	WindowSeconds int
}

// StateTableQuery lists entities of a state schema.
type StateTableQuery struct {
	SchemaID cssa.SchemaID
	Columns  []string
	Limit    int
}

// LogsQuery shows log records at or above a severity.
type LogsQuery struct {
	SeverityMin int
	Limit       int
}

// Derived is a derived series defined over declared descriptors (A.6, A.8).
// For errorRate and availability, Denominator equals Numerator: the one
// requests descriptor.
type Derived struct {
	ID          string
	Expression  string
	Numerator   cssa.DescriptorID
	Denominator cssa.DescriptorID
}

// Error is a refusal: the field and the reason. Path is the manifest's own
// field notation, for example panels[2].query.windowSeconds.
type Error struct {
	Path   string
	Reason string
}

func (e *Error) Error() string {
	if e.Path == "" {
		return e.Reason
	}
	return e.Path + ": " + e.Reason
}

func refuse(path, format string, a ...any) error {
	return &Error{Path: path, Reason: fmt.Sprintf(format, a...)}
}

type validator struct{}

// Validator returns the fleet's cssa.ManifestValidator (A.7). It is
// stateless, so one value serves every engine.
func Validator() cssa.ManifestValidator { return validator{} }

// Validate refuses a manifest Parse would refuse.
func (validator) Validate(raw jsontext.Value, c *cssa.Catalog) error {
	_, err := Parse(raw, c)
	return err
}
