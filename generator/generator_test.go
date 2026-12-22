package generator

import (
	"testing"
)

// TestGenerate_Success ensures that the generator can produce a valid world without errors.
func TestGenerate_Success(t *testing.T) {
	for i := 0; i < 20; i++ { // Run multiple times for confidence
		config := DefaultConfig()
		startRoom, err := Generate(config)

		if err != nil {
			t.Fatalf("Generate() failed on iteration %d: %v", i, err)
		}
		if startRoom == nil {
			t.Fatalf("Generate() returned a nil startRoom on iteration %d", i)
		}
	}
}

// TestGenerate_ConfigValidation ensures the generator fails gracefully with bad config.
func TestGenerate_ConfigValidation(t *testing.T) {
	config := DefaultConfig()
	// Create an impossible configuration
	config.NumberOfRooms = len(config.RoomNamePool) + 1

	_, err := Generate(config)
	if err == nil {
		t.Fatal("Generate() should have failed with an impossible config, but it did not.")
	}
}

// TestGenerate_TooFewRoomsForItems used to spin forever looking for an empty room.
func TestGenerate_TooFewRoomsForItems(t *testing.T) {
	config := DefaultConfig()
	config.NumberOfRooms = 5
	config.ExtraItems = []string{"sword", "shield", "spoon"}
	if _, err := Generate(config); err == nil {
		t.Fatal("Generate() should fail when there are more items than empty rooms")
	}
}

// TestGenerate_PathTooShortForDarkRoom checks that a short path is an error, not a panic.
func TestGenerate_PathTooShortForDarkRoom(t *testing.T) {
	config := DefaultConfig()
	config.NumberOfRooms = 3
	config.MinPathToTreasure = 2
	if _, err := Generate(config); err == nil {
		t.Fatal("Generate() should fail when no room lies between the start and the locked door")
	}
}
