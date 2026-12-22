package generator

import (
	"errors"
	"fmt"
	"math/rand"
	"text-adventure-v2/world"
)

// placePuzzles finds a path for the main puzzle and places the locked door, the key in a dark room
// and the torch that lights it.
func placePuzzles(config Config, startRoom *world.Room, allRooms map[string]*world.Room) error {
	// Find the longest path to a dead end to be the treasure room.
	path, err := findLongestPath(startRoom, allRooms)
	if err != nil {
		return err
	}

	if len(path) < config.MinPathToTreasure {
		return errors.New("could not find a path long enough to satisfy MinPathToTreasure")
	}

	// The end of the path is the treasure room.
	treasureRoom := path[len(path)-1]
	treasureRoom.Name = "Treasure Room"
	treasureRoom.Description = "You have found the treasure room! A large chest sits in the center."
	treasureRoom.Items = append(treasureRoom.Items, &world.Item{Name: "treasure", Description: "A chest full of gold!"})

	// Place the locked door right before the treasure room.
	doorIndex := len(path) - 2
	if doorIndex < 2 {
		return errors.New("path is too short to fit a dark room between the start and the locked door")
	}
	doorRoom := path[doorIndex]
	nextRoomInPath := path[doorIndex+1]
	for _, exit := range doorRoom.Exits {
		if exit.Room == nextRoomInPath {
			exit.Locked = true
			break
		}
	}

	// Hide the key in a dark room on the path, after the start room and before the locked door.
	keyRoom := path[1+rand.Intn(doorIndex-1)]
	keyRoom.Items = append(keyRoom.Items, &world.Item{Name: "key", Description: "A small, rusty key."})
	keyRoom.Dark = true

	// The torch cannot land in the dark room or behind the locked door: both already hold an item.
	if err := placeInEmptyRoom(&world.Item{Name: "torch", Description: "A dry torch, ready to light."}, startRoom, allRooms); err != nil {
		return err
	}

	// Place extra items
	for _, itemName := range config.ExtraItems {
		if err := placeInEmptyRoom(&world.Item{Name: itemName, Description: "An extra item."}, startRoom, allRooms); err != nil {
			return err
		}
	}

	return nil
}

// placeInEmptyRoom puts an item in a random room that holds nothing yet, never the start room.
func placeInEmptyRoom(item *world.Item, startRoom *world.Room, allRooms map[string]*world.Room) error {
	var empty []*world.Room
	for _, room := range allRooms {
		if room != startRoom && len(room.Items) == 0 {
			empty = append(empty, room)
		}
	}
	if len(empty) == 0 {
		return fmt.Errorf("no empty room left for the %s", item.Name)
	}
	room := empty[rand.Intn(len(empty))]
	room.Items = append(room.Items, item)
	return nil
}

// findLongestPath uses BFS to find the longest path from the start room to any other room.
func findLongestPath(start *world.Room, allRooms map[string]*world.Room) ([]*world.Room, error) {
	var longestPath []*world.Room

	for _, room := range allRooms {
		if room == start {
			continue
		}

		path, err := bfs(start, room)
		if err != nil {
			continue // Should not happen in a connected graph
		}
		if len(path) > len(longestPath) {
			longestPath = path
		}
	}

	if len(longestPath) == 0 {
		return nil, errors.New("could not find any path from the start room")
	}

	return longestPath, nil
}

// bfs finds the shortest path between two rooms.
func bfs(start, end *world.Room) ([]*world.Room, error) {
	queue := [][]*world.Room{{start}}
	visited := map[*world.Room]bool{start: true}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		node := path[len(path)-1]

		if node == end {
			return path, nil
		}

		for _, exit := range node.Exits {
			if !visited[exit.Room] {
				visited[exit.Room] = true
				newPath := make([]*world.Room, len(path))
				copy(newPath, path)
				newPath = append(newPath, exit.Room)
				queue = append(queue, newPath)
			}
		}
	}

	return nil, errors.New("no path found between start and end")
}
