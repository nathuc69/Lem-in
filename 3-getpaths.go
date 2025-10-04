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

	found := false
	for len(queue) > 0 && !found {
		u := queue[0]
		queue = queue[1:]

		for i, e := range G.Adj[u] { // on parcoure la liste d'adjacences, arête par arête (e : edge)
			if e.Capacity-e.Flow > 0 && levels[e.To] == -1 { //si la valeur est encore à -1, c'est le gage que le sommet n'a pas été visité encore
				/* "e.Capacity - e.Flow > 0" : le flux n'a pas rempli toute la capacité,
				ie le tunnel est libre d'accueillir une fourmi*/
				levels[e.To] = levels[u] + 1 //alors on enregistre la distance...
				parent[e.To] = [2]int{u, i}  //...et le parent (u est le sommet précédent)
				if e.To == sink {            //si on atteint le sommet du 'puits' on stoppe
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
func EdmondKarp(G *types.Graph, source, sink int) int {
	flow := 0

	for {
		found, parent := bfs(G, source, sink)
		if !found {
			break
		}

		// augmenter le flot le long du chemin trouvé
		increment := 1
		v := sink
		for v != source {
			u, ei := parent[v][0], parent[v][1]
			G.Adj[u][ei].Flow += increment
			rev := G.Adj[u][ei].Rev
			G.Adj[v][rev].Flow -= increment
			v = u
		}
		flow += increment
	}
	return flow
}

// DFS Depth First Search - sur les arcs de flow == 1 pour reconstruire les chemins
// explore le graphe en profondeur (on suit un chemin jusqu’au bout avant de revenir en arrière)
func dfsFindPath(G *types.Graph, u, sink int, visited []bool, path *[]int) bool {
	if u == sink {
		*path = append(*path, u)
		return true
	}
	visited[u] = true

	for i := range G.Adj[u] {
		e := &G.Adj[u][i]
		if e.Flow > 0 && !visited[e.To] {
			// Marquer l’arête comme utilisée
			//g.Adj[u][i].Flow = 0
			e.Flow -= 1 //on consomme une unité de flow

			*path = append(*path, u)
			if dfsFindPath(G, e.To, sink, visited, path) {
				return true
			}
			e.Flow += 1 // rollback si échec
			*path = (*path)[:len(*path)-1]
		}
	}
	return false
}

// *MARK: ExtractPaths
// Extraction des chemins après Edmond-Karp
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
