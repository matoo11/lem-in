package functions

type Ant struct {
	ID   int
	Room string
	Done bool
	Path []string
	Name int
}

type Room struct {
	roomID string
	Links  []string
}

type Graph struct {
	Ants  []*Ant
	Rooms map[string]*Room
	Start string
	End   string
}
