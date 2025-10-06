package main

import (
	"fmt"
	"lem-in/visu/export"
	"os"
)

/*
0-Lecture des arguments CLI
1-Récupération des données: 'ReadInput'
2-Construction du graphe de flot (Tree) abstrait (arêtes et noeuds/sommets)
3-Récupération de l'ensemble des chemins possibles et optimisés (algo BFS+Edmond-Karp+DFS)
4-Répartition des fourmis (algo Greedy)
5-Impression du fichier d’entrée
6-Simulation : on envoie la répartition des fourmis à travers les chemins définis par l'analyse du réseau
7-Exportation des données des tour à tour pour un visualizer
*/

func main() {
	//*MARK: 0- os.args
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("ERROR: Wrong number of arguments 🐜🐜🐜\n[USAGE CLI:] go run . <input-file(without '.txt')>\n[VISUALIZER:] go run . <input-file(without '.txt')> visual")
		return
	}

	data := "test0" // Par défaut on lance le 'test0.txt'...
	if len(os.Args) >= 2 {
		data = os.Args[1] //...sinon ce sera le fichier passé en argument
	}

	var runVisu bool
	if len(os.Args) == 3 {
		if os.Args[2] == "visual" {
			runVisu = true
		} else {
			fmt.Println("ERROR: wrong command\n[VISUALIZER:] go run . <input-file(without '.txt')> visual")
			return
		}
	}

	//*MARK: 1- ReadInput
	// Lecture du fichier '.txt'
	roomsList, tunnelsList, startRoom, endRoom, antsNumber, err := ReadInput("./test/" + data + ".txt")

	if err != nil {
		fmt.Println("ERROR: invalid data format,", err)
		return
	}
	if antsNumber <= 0 {
		fmt.Println("ERROR: invalid data format, no 🐜🐜🐜 to simulate.")
		return
	}

	//*MARK: 2- BuildTree
	G, source, sink, idToRoom := BuildTree(roomsList, tunnelsList, startRoom, endRoom)

	// Trouver les chemins (parallèles et optimisés pour du flux)
	/*-BFS Breadth-First-Search = trouver le chemin le plus court
	  -FF Ford-Fulkerson = choisir n'importe quel chemin ou le flux peut encore passer.
	   L'image est celle d'une 'source' dont on veut acheminer l'eau vers un 'puits'
	   via un réseau de tuyaux de capacités différentes.
	   (dans notre cas chaque tunnel a une capacité de 1)
	  -EK Edmond-Karp = FF + BFS, acheminer les fourmis/l'eau
	   le plus vite possible de l'entrée/source vers la sortie/puits
	   = Notion de flux maximal,
	   utiliser en parallèle tous les chemins les plus courts disponibles*/
	//*MARK: 3- GetPaths
	flow := EdmondKarp(G, source, sink) //=EK, ie BFS appliqué sur le résultat précédent de FF
	if flow == 0 {
		fmt.Println("ERROR: invalid data format, no path found.")
		return
	}

	pathsList := ExtractPaths(G, source, sink, idToRoom)
	if len(pathsList) == 0 {
		fmt.Println("ERROR: invalid data format, no path between start and end.")
		return
	}

	//*MARK: 4- AssignAnts
	// Ordonnancement des fourmis/flux
	antsPerPath := DistributeAnts(pathsList, antsNumber)
	assignedAnts := AssignAnts(pathsList, antsPerPath, antsNumber)

	//*MARK: 7- Visualization V2
	if runVisu {
		err := export.BuildExport(
			assignedAnts,
			roomsList,
			tunnelsList,
			startRoom,
			endRoom,
			"./visu/output.json")
		if err != nil {
			fmt.Println("ERROR: cannot create visu/output.json:", err)
			return
		}

		fmt.Println("visual data created: 'visu/output.json'")
		fmt.Println("now launch server => `go run visu/server.go`")
		return
	}

	//*MARK: 5- PrintInput
	// Affichage terminal des données d'Input
	PrintInputFile("./test/" + data + ".txt")

	//*MARK: 6- RunSimulation
	// Lancement de simulation tour à tour
	RunSimulation(assignedAnts, tunnelsList)

}
