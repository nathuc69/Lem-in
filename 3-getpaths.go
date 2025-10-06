package main

import "lem-in/types"

// BFS Breadth First Search
// explore le graphe par couches (niveau par niveau)
func bfs(G *types.Graph, source, sink int) (bool, [][2]int) {
	n := len(G.Adj)
	queue := []int{source} //démarage des sommets à explorer
	levels := make([]int, n)
	for i := range levels {
		levels[i] = -1
	}
	/*'levels' est un tableau d'enregistrement des niveaux, ie des distances à la source,
	  toutes initialisées à -1*/
	levels[source] = 0

	parent := make([][2]int, n)
	for i := range parent {
		parent[i] = [2]int{-1, -1}
	}
	/*la tableau 'parent' sert à enregistrer le chemin emprunté
	  (la liste de sommets "parents") afin de pouvoir le reconstruire
	  à l’envers une fois le puits atteint.
	  c'est donc LUI le "chemin le plus court"*/

	found := false
	for len(queue) > 0 && !found {
		u := queue[0]
		queue = queue[1:]

		for i, e := range G.Adj[u] { // on parcoure la liste d'adjacences, arête par arête (e : edge)
			if e.Capacity-e.Flow > 0 && levels[e.To] == -1 { //2- si la valeur est encore à -1, c'est le gage que le sommet n'a pas été visité encore
				/* 1- "e.Capacity - e.Flow > 0" : le flux n'a pas rempli toute la capacité,
				ie le tunnel est libre d'accueillir une fourmi*/
				//ce sont les 2 conditions pour visiter un voisin
				levels[e.To] = levels[u] + 1 //alors on enregistre la distance...
				parent[e.To] = [2]int{u, i}  //...et le parent (u est le sommet précédent)
				/*parent[e.To] est un tableau à 2 éléments : [u, i]
				  u : le sommet parent de e.To dans le chemin
				  i : l’indice de l’arête dans G.Adj[u] qui mène à e.To*/

				if e.To == sink { //si on atteint le sommet du 'puits' on stoppe
					found = true
					break
				}
				queue = append(queue, e.To)
			}
		}
	}
	return found, parent
}

/* exemple de graph: source → A → B → sink

BFS explore source, puis A, puis B, puis sink.
Quand on atteint sink, on a :
parent[A] = (source, idx)
parent[B] = (A, idx)
parent[sink] = (B, idx)
En remontant les parents depuis sink, on reconstruit le chemin complet : source → A → B → sink.
*/

// *MARK: EdmondKarp
/* = flot maximum en trouvant à chaque itération un chemin augmentant le plus court
   (en nombre d’arêtes) entre la source et le puits, dans un graphe de flot*/
func EdmondKarp(G *types.Graph, source, sink int) int {
	flow := 0

	for {
		found, parent := bfs(G, source, sink)
		if !found {
			break
		} //si je trouve encore un chemin grâce au BFS...

		// ...augmenter de "increment" le flot le long du chemin trouvé : ***
		increment := 1 //capacité du flot, ici 1 fourmi à la fois
		//sinon ce serait 'edge.capacity - edge.flow', edge étant G.Adj[u][ei]
		v := sink
		/*on part du puits, et on reconstruit le chemin inverse
		  avec le tableau 'parent' du BFS:*/
		for v != source {
			u, ei := parent[v][0], parent[v][1]
			G.Adj[u][ei].Flow += increment /*mise à jour du flot direct sur l’arête*/
			rev := G.Adj[u][ei].Rev
			G.Adj[v][rev].Flow -= increment /*mise à jour du flot inverse sur l’arête résiduelle*/
			v = u
		}
		flow += increment // ***
	}
	return flow
}

/*le nombre "flow" me donne le nombre de chemins utilisables en parallèle pour maximiser le flot*/

// DFS Depth First Search - sur les arcs de flow == 1 pour reconstruire les chemins
// explore le graphe en profondeur (on suit un chemin jusqu’au bout avant de revenir en arrière)
func dfsFindPath(G *types.Graph, u, sink int, visited []bool, path *[]int) bool {
	if u == sink {
		*path = append(*path, u)
		return true
	}
	/* Si on atteint le puits (sink), on ajoute ce sommet à 'path'
	et on retourne 'true' = chemin complet trouvé*/
	visited[u] = true //le sommet est marqué comme visité

	for i := range G.Adj[u] {
		e := &G.Adj[u][i]                 // on parcoure toutes les arêtes sortantes de u
		if e.Flow > 0 && !visited[e.To] { // on ne suit que les arêtes où du flot existe encore
			e.Flow -= 1              //on consomme une unité de flow
			*path = append(*path, u) // on ajoute le sommet courant au path

			if dfsFindPath(G, e.To, sink, visited, path) {
				return true
			}
			e.Flow += 1                    // rollback si échec ie on atteint jamais 'sink' et on reconstitue le flot an arrière...
			*path = (*path)[:len(*path)-1] //on enlève le sommet courant de 'path'
		}
	}
	return false
}

/*C'est une fonction qui transforme le graphe de flux (après Edmonds-Karp)
  en une liste concrète de chemins utilisés par les fourmis*/

// *MARK: ExtractPaths
// Extraction des chemins après Edmond-Karp + DFS sur un graphe de flot
// Reconstruction de cette liste de chemins dans le cadre lem-in "salle/tunnel":
func ExtractPaths(G *types.Graph, source, sink int, idToRoom map[int]*types.Room) [][]*types.Room {
	var paths [][]*types.Room

	for {
		visited := make([]bool, len(G.Adj))
		path := []int{}
		if !dfsFindPath(G, source, sink, visited, &path) {
			break
		}
		//convertir en chemin de salles
		var roomPath []*types.Room
		for _, node := range path {
			if node%2 == 0 { // noeud "in"
				roomID := node / 2
				if room, ok := idToRoom[roomID]; ok {
					roomPath = append(roomPath, room)
				}
			}
		}
		paths = append(paths, roomPath)
	}
	return paths
}
