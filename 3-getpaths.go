package main

func EdmondKarp(g *GraphNode, source, sink int) int {
	flow := 0
	n := len(g.Adj)

	for {
		queue := []int{source}
		levels := make([]int, n)
		for i := range levels {
			levels[i] = -1
		}
		levels[source] = 0
		parent := make([][2]int, n)

		for i := range parent {
			parent[i] = [2]int{-1, -1}
		}

		found := false
		for len(queue) > 0 && !found {
			u := queue[0]
			queue = queue[1:]

			for i, e := range g.Adj[u] {
				if e.Capacity-e.Flow > 0 && levels[e.To] == -1 {
					levels[e.To] = levels[u] + 1
					parent[e.To] = [2]int{u, i}
					if e.To == sink {
						found = true
						break
					}
					queue = append(queue, e.To)
				}
			}
		}

		if !found {
			break
		}

		// augmenter le flot le long du chemin trouvé
		increment := 1
		v := sink
		for v != source {
			u, ei := parent[v][0], parent[v][1]
			g.Adj[u][ei].Flow += increment
			rev := g.Adj[u][ei].Rev
			g.Adj[v][rev].Flow -= increment
			v = u
		}

		flow += increment
	}

	return flow
}

// Extraction des chemins après Edmond-Karp
func ExtractPathsFromFlow(g *GraphNode, source, sink int, idToRoom map[int]*Room) [][]*Room {
	var paths [][]*Room

	for {
		visited := make([]bool, len(g.Adj))
		path := []int{}
		if !dfsFindPath(g, source, sink, visited, &path) {
			break
		}
		//convertir en chemin de salles
		var roomPath []*Room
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

// DFS sur les arcs de flow == 1 pour reconstruire les chemins
func dfsFindPath(g *GraphNode, u, sink int, visited []bool, path *[]int) bool {
	if u == sink {
		*path = append(*path, u)
		return true
	}
	visited[u] = true

	for i := range g.Adj[u] {
		e := &g.Adj[u][i]
		if e.Flow > 0 && !visited[e.To] {
			// Marquer l’arête comme utilisée
			//g.Adj[u][i].Flow = 0
			e.Flow -= 1 //on consomme une unté de flow

			*path = append(*path, u)
			if dfsFindPath(g, e.To, sink, visited, path) {
				return true
			}
			e.Flow += 1 // rollback si échec
			*path = (*path)[:len(*path)-1]
		}
	}
	return false
}
