package main

// fonction ajouter une arête/tunnel/tuyau/branche
func (G *Graph) AddEdge(from, to, capacity int) {
	G.Adj[from] = append(G.Adj[from], Edge{
		To:       to,
		Rev:      len(G.Adj[to]),
		Capacity: capacity})
	G.Adj[to] = append(G.Adj[to], Edge{
		To:       from,
		Rev:      len(G.Adj[from]) - 1,
		Capacity: 0}) // edge reverse
}

func inID(i int) int  { return i * 2 }   // i*2 = room_in
func outID(i int) int { return i*2 + 1 } //i*2+1 = room_out
/* notion de "node splitting" : le noeud est considéré comme une arête dont
les extrémités/sommets sont l'entrée et la sortie de la salle: 'room_in' et 'room_out'
si on a 'n' salles, on a '2n' sommets
la ième salle a un sommet d'entrée d'indice 2i, sortie : 2i+1*/

// *MARK: BuildNetwork
// BuildNetwork crée le graph/réseau, orienté, avec divisions des noeuds/salles (room_in -> room_out)
func BuildNetwork(roomsList []*Room, tunnelsList []*Tunnel, startRoom, endRoom *Room) (*Graph, int, int, map[int]*Room) {
	n := len(roomsList)
	nameToID := make(map[string]int)
	idToRoom := make(map[int]*Room)

	for i, r := range roomsList {
		nameToID[r.Name] = i
		idToRoom[i] = r
	}

	// initialiser tout le réseau vide a "n" noeuds/salles
	graphSize := n * 2 // 2n sommets
	G := &Graph{Adj: make([][]Edge, graphSize)}

	// Ajouter "arcs internes" room_in -> room_out
	for i, r := range roomsList {
		capacity := 1 // capacité 1 fourmi par salle
		if r == startRoom || r == endRoom {
			capacity = 1000000 // capacité élevée pour startRoom et endRoom, plafonnée à 1M
		}
		G.AddEdge(inID(i), outID(i), capacity)
	}

	// Ajouter tunnels : arcs room_out -> room_in
	for _, t := range tunnelsList {
		fromID, ok1 := nameToID[t.Entrance.Name]
		toID, ok2 := nameToID[t.Exit.Name]
		if !ok1 || !ok2 {
			continue // tunnel invalide
		}
		// Tunnel bidirectionnel (si le tunnel est non-orienté)
		G.AddEdge(outID(fromID), inID(toID), 1)
		G.AddEdge(outID(toID), inID(fromID), 1)
	}

	source := inID(nameToID[startRoom.Name])
	sink := outID(nameToID[endRoom.Name])
	return G, source, sink, idToRoom
}
