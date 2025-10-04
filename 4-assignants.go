package main

import "lem-in/types"

// *MARK: DistributeAnts
func DistributeAnts(pathsList [][]*types.Room, antsNumber int) []int {
	k := len(pathsList)            //nombre de chemins
	antsPerPath := make([]int, k)  //ou antsQueue ? tableau qui liste combien de fourmis vont sur chaque chemin
	pathsLengths := make([]int, k) //longueur de chaque chemin...
	for i, p := range pathsList {
		pathsLengths[i] = len(p) - 1 // ... = nombre d’arêtes/tunnels/tuyaux
	}

	//algo dit "glouton/greedy":-----------------------------
	for antsNumber > 0 {
		//chercher le chemin qui permet un passage rapide
		minIndex := 0
		shortest := pathsLengths[0] + antsPerPath[0] //car le 1er chemin de la liste -pathsList[0]- est censé être le plus rapide/court grâce au BFS
		for i := 1; i < k; i++ {
			size := pathsLengths[i] + antsPerPath[i]
			if size < shortest {
				shortest = size
				minIndex = i
			}
		}
		antsPerPath[minIndex]++
		antsNumber--
	}
	return antsPerPath //------------------------------------
}

// *MARK: AssignAnts
func AssignAnts(pathsList [][]*types.Room, antsPerPath []int, antsNumber int) []*types.Ant {
	var assignedAnts []*types.Ant
	antID := 1
	maxAnts := antsNumber

	for maxAnts > 0 {
		for i, path := range pathsList {
			if antsPerPath[i] > 0 {
				assignedAnts = append(assignedAnts, &types.Ant{ID: antID, Path: path, Position: 0}) //on "construit" une fourmi
				antID++
				antsPerPath[i]--
				maxAnts--
				if maxAnts == 0 {
					break
				}
			}
		}
	}
	return assignedAnts
}
