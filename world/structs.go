package world

// Item represents an object that can be picked up and dropped.
type Item struct {
	Name        string
	Description string
}

// Exit represents a connection from one room to another.
type Exit struct {
	Room   *Room
	Locked bool
}

// Room represents a location in the game world.
type Room struct {
	Name        string
	Description string
	NPC         *NPC // nil when nobody is here
	Exits       map[string]*Exit
	Items       []*Item
	X, Y        int
}

// NPC is a character who stays in one room and can be talked to.
type NPC struct {
	Name     string
	Intro    string // what the player sees on entering the room
	Greeting string // said the first time they talk
	Talks    int    // how many times the player has talked to them
}

// Player represents the user in the game.
type Player struct {
	Name      string
	Location  *Room
	Inventory []*Item
}
