package domain


type Graph struct { //stored as a set of rooms struct
	Rooms map[string]*Room
	Start *Room
	End   *Room
}
