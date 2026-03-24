package domain
type Graph struct {
	Rooms map[string]*Room
	Start *Room
	End   *Room
}