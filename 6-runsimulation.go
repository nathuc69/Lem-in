package main

import (
	"fmt"
	"strings"
)

func RunSimulation(assignedAnts []*Ant) {
	if len(assignedAnts) == 0 {
		return
	}

	// Tableau associatif "clé"/"valeur": "salle"/"antID" (pour contrôler occupation)
	occupied := make(map[string]int)

	// 'startRoom' et 'endRoom' peuvent contenir plusieurs fourmis, elles sont exclues de 'occupied'
	startRoomName := assignedAnts[0].Path[0].Name
	endRoomName := assignedAnts[0].Path[len(assignedAnts[0].Path)-1].Name

	total := len(assignedAnts)
	finished := 0
	turns := 0

	for finished < total {
		moves := []string{}
		usedTunnels := make(map[string]bool) // tunnel non-orienté, clé 'A-B' ou 'B-A'

		// Parcourir dans l’ordre
		for _, ant := range assignedAnts {
			if ant.Position == len(ant.Path)-1 {
				continue // déjà arrivé
			}
			currRoom := ant.Path[ant.Position]
			nextRoom := ant.Path[ant.Position+1]

			//générer la clé du tunnel curr-next
			//tunnelKey := fmt.Sprintf("%s-%s", currRoom.Name, nextRoom.Name)
			//si  tunnels non orientés:
			//key := fmt.Sprintf("%s-%s", min(curr.Name, next.Name), max(curr.Name, next.Name))
			var tunnelKey string
			if currRoom.Name < nextRoom.Name {
				tunnelKey = currRoom.Name + "-" + nextRoom.Name
			} else {
				tunnelKey = nextRoom.Name + "-" + currRoom.Name
			}
			if usedTunnels[tunnelKey] {
				continue //tunnel déjà utilisé ce tour
			}

			// Vérifier occupation sauf si end
			if nextRoom.Name != endRoomName {
				if _, taken := occupied[nextRoom.Name]; taken {
					continue // bloqué
				}
			}

			// Libérer la salle actuelle sauf start
			if currRoom.Name != startRoomName {
				delete(occupied, currRoom.Name)
			}

			// Occuper la salle suivante sauf end
			if nextRoom.Name != endRoomName {
				occupied[nextRoom.Name] = ant.ID
			}

			//marquer le tunnel comme utilisé ce tour
			usedTunnels[tunnelKey] = true

			ant.Position++
			moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, nextRoom.Name))

			if ant.Position == len(ant.Path)-1 {
				finished++
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
			turns++
		}
	}

	fmt.Printf("(N° of turns: %d)\n", turns)
}
