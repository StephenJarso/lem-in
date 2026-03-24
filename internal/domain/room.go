package domain

type Room struct {
	Name       string
	X, Y       int
	//Type       RoomType
	Links      []*Room
	OccupiedBy int
}