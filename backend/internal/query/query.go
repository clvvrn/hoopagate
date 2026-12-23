package query

type Direction string

const (
	Incoming Direction = "incoming"
	Outgoing Direction = "outgoing"
)

type ReturnKind string

const (
	ReturnTarget ReturnKind = "target"
	ReturnEdge   ReturnKind = "edge"
	ReturnPath   ReturnKind = "path"
)

const (
	OpEq  = "eq"
	OpNe  = "ne"
	OpGt  = "gt"
	OpGte = "gte"
	OpLt  = "lt"
	OpLte = "lte"
	OpIn  = "in"
)

type Filter struct {
	Key   string
	Op    string
	Value any
}

type Node struct {
	Label string
	Where []Filter
}

type Follow struct {
	Edge      string
	Direction Direction
	MinHops   int
	MaxHops   int
	MinDepth  int
	MaxDepth  int
	Where     []Filter
}

type Step struct {
	Follow Follow
	Target Node
}

type ReturnItem struct {
	Kind   ReturnKind
	Step   int
	Column string
}

type OrderKind string

const (
	OrderTarget     OrderKind = "target"
	OrderPathLength OrderKind = "path.length"
)

type Order struct {
	Kind     OrderKind
	Step     int
	Property string
	Desc     bool
}

type Query struct {
	Start   Node
	Steps   []Step
	Returns []ReturnItem
	OrderBy []Order
	Flat    bool
	Limit   int
}
