package main

import (
	"fmt"
	"lem-in/types"
	"strings"
)

func findTunnel(a, b *types.Room, tunnels []*types.Tunnel) *types.Tunnel {
	for _, t := range tunnels {
		if (t.Entrance == a && t.Exit == b) || (t.Entrance == b && t.Exit == a) {
			return t
		}
	}
	return nil
}

func RunSimulation(assignedAnts []*types.Ant, tunnelsList []*types.Tunnel) {
	if len(assignedAnts) == 0 {
		return
	}

	// Tableau associatif "clé"/"valeur": "salle"/"antID" (pour contrôler occupation)
	occupied := make(map[string]int)

	// 'startRoom' et 'endRoom' peuvent contenir plusieurs fourmis, elles sont exclues de 'occupied'
	startRoom := assignedAnts[0].Path[0].Name
	endRoom := assignedAnts[0].Path[len(assignedAnts[0].Path)-1].Name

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

			tunnel := findTunnel(currRoom, nextRoom, tunnelsList)
			if usedTunnels[tunnel.Name] {
				continue
			}
			//marquer le tunnel comme utilisé ce tour
			usedTunnels[tunnel.Name] = true

			// Vérifier occupation sauf si end
			if nextRoom.Name != endRoom {
				if _, taken := occupied[nextRoom.Name]; taken {
					continue // bloqué
				}
			}

			// Libérer la salle actuelle sauf start
			if currRoom.Name != startRoom {
				delete(occupied, currRoom.Name)
			}

			// Occuper la salle suivante sauf end
			if nextRoom.Name != endRoom {
				occupied[nextRoom.Name] = ant.ID
			}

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
