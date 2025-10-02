package main

import (
	"encoding/json"
	"fmt"
	"os"
)

/*
0-Lecture des arguments CLI
1-Récupération des données: 'ReadInput'
2-Construction du réseau abstrait (branches et noeuds)
3-Récupération de l'ensemble des chemins possibles et optimisés (algo Edmond-Karp)
4-Impression du fichier d’entrée
5-Répartition des fourmis (algo Greedy)
6-Simulation : on envoie la répartition des fourmis à travers les chemins définis par l'analyse du réseau
*/

func main() {
	//*MARK: 0- os.args
	if len(os.Args) > 2 {
		fmt.Println("ERROR: Too Many Arguments 🐜🐜🐜\n[USAGE] go run . <input-file>(without '.txt')")
		return
	}
	data := "test0" // Par défaut on lance le 'test0.txt'...
	if len(os.Args) == 2 {
		data = os.Args[1] //...sinon ce sera le fichier passé en argument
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

	//*MARK: 2- BuildNetwork
	G, source, sink, idToRoom := BuildNetwork(roomsList, tunnelsList, startRoom, endRoom)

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

	//*MARK: 4- PrintInput
	// Affichage terminal des données d'Input
	PrintInputFile("./test/" + data + ".txt")

	//*MARK: 5- AssignAnts
	// Ordonnancement des fourmis/flux
	antsPerPath := DistributeAnts(pathsList, antsNumber)
	assignedAnts := AssignAnts(pathsList, antsPerPath, antsNumber)

	//*MARK: 6- RunSimulation
	// Lancement de simulation tour à tour
	RunSimulation(assignedAnts, tunnelsList)

	//*MARK: 7- Visualization
	if runVisu {
		export := BuildExport(assignedAnts, roomsList, tunnelsList, startRoom, endRoom)
		f, err := os.Create("./visu/output.json")
		if err != nil {
			fmt.Println("ERROR: cannot create visu/output.json:", err)
			return
		}
		defer f.Close()

		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		enc.Encode(export)

		fmt.Println("(visualisation created: visu/output.json)")
		fmt.Println("now run => `go run visu/server.go`")
		//fmt.Println("and check http://localhost:8084/index.html")
		return
	}
}
