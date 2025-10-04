package export

import (
	"encoding/json"
	"lem-in/types"
	"os"
	"path/filepath"
)

//******************************************
/*MARK: les structures
d'export json*/

type RoomExport struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
}

type LinkExport struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type MoveExport struct {
	Ant  int    `json:"ant"`
	Room string `json:"room"`
}

type SimulationExport struct {
	Rooms     []RoomExport   `json:"rooms"`
	Links     []LinkExport   `json:"links"`
	Turns     [][]MoveExport `json:"turns"`
	StartRoom RoomExport     `json:"startRoom"`
	EndRoom   RoomExport     `json:"endRoom"`
}

//******************************************
/*MARK: BuildExport
 */
func BuildExport(assignedAnts []*types.Ant,
	rooms []*types.Room,
	tunnels []*types.Tunnel,
	startRoom *types.Room,
	endRoom *types.Room,
	outputPath string) error {
	// 1. Rooms
	var roomsOut []RoomExport
	for _, r := range rooms {
		roomsOut = append(roomsOut, RoomExport{ID: r.Name, X: r.X, Y: r.Y})
	}

	// 2. Links
	var linksOut []LinkExport
	for _, t := range tunnels {
		linksOut = append(linksOut, LinkExport{From: t.Entrance.Name, To: t.Exit.Name})
	}

	// 3. Turns (simulation)
	var turns [][]MoveExport
	antsCopy := make([]*types.Ant, len(assignedAnts))
	copy(antsCopy, assignedAnts)

	finished := 0
	total := len(antsCopy)
	occupied := make(map[string]int)

	/*startRoom := antsCopy[0].Path[0].Name
	endRoom := antsCopy[0].Path[len(antsCopy[0].Path)-1].Name*/

	for finished < total {
		var moves []MoveExport
		usedTunnels := make(map[string]bool)

		for _, ant := range antsCopy {
			if ant.Position == len(ant.Path)-1 {
				continue
			}
			curr := ant.Path[ant.Position]
			next := ant.Path[ant.Position+1]

			tunnelName := curr.Name + "-" + next.Name
			if usedTunnels[tunnelName] {
				continue
			}
			usedTunnels[tunnelName] = true

			if next.Name != endRoom.Name {
				if _, taken := occupied[next.Name]; taken {
					continue
				}
			}

			if curr.Name != startRoom.Name {
				delete(occupied, curr.Name)
			}
			if next.Name != endRoom.Name {
				occupied[next.Name] = ant.ID
			}

			ant.Position++
			moves = append(moves, MoveExport{Ant: ant.ID, Room: next.Name})

			if ant.Position == len(ant.Path)-1 {
				finished++
			}
		}

		if len(moves) > 0 {
			turns = append(turns, moves)
		}
	}

	export := SimulationExport{
		Rooms: roomsOut,
		Links: linksOut,
		Turns: turns,
		StartRoom: RoomExport{
			ID: startRoom.Name,
			X:  startRoom.X,
			Y:  startRoom.Y,
		},
		EndRoom: RoomExport{
			ID: endRoom.Name,
			X:  endRoom.X,
			Y:  endRoom.Y,
		},
	}

	// 4. Écriture du fichier
	f, err := os.Create(filepath.Clean(outputPath))
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(export)
}
