package main

// initialiser tout le réseau vide a "n" noeuds/sommets/salles
func NewGraph(n int) *GraphNode {
	return &GraphNode{Adj: make([][]Edge, n)}
}

// fonction ajouter une arête/tunnel/tuyau/branche
func (g *GraphNode) AddEdge(from, to, capacity int) {
	g.Adj[from] = append(g.Adj[from], Edge{
		To:       to,
		Rev:      len(g.Adj[to]),
		Capacity: capacity})
	g.Adj[to] = append(g.Adj[to], Edge{
		To:       from,
		Rev:      len(g.Adj[from]) - 1,
		Capacity: 0}) // edge reverse
}

func inID(i int) int  { return i * 2 }   // i*2 = room_in
func outID(i int) int { return i*2 + 1 } //i*2+1 = room_out
/* notion de "node splitting" : le noeud/salle est considéré comme une arête/tunnel dont
les extrémités/sommets sont l'entrée et la sortie de la salle room_in et room_out
si on a 'n' salles, on a '2n' sommets
la ième salle a un sommet d'entré d'indice 2i, sortie : 2i+1*/

// *MARK: BuildNetwork
// BuildNetwork crée le graph/réseau, orienté, avec divisions des noeuds/salles (room_in -> room_out)
func BuildNetwork(roomsList []*Room, tunnelsList []*Tunnel, startRoom, endRoom *Room) (*GraphNode, int, int, map[int]*Room) {
	n := len(roomsList)
	nameToID := make(map[string]int)
	idToRoom := make(map[int]*Room)

	for i, r := range roomsList {
		nameToID[r.Name] = i
		idToRoom[i] = r
	}

	graphSize := n * 2 // 2n sommets
	g := NewGraph(graphSize)

	// Ajouter "arcs internes" room_in -> room_out
	for i, r := range roomsList {
		capacity := 1 // capacité 1 d'une salle
		if r == startRoom || r == endRoom {
			capacity = 1000000 // capacité élevée pour start et end, plafonnée à 1M
		}
		g.AddEdge(inID(i), outID(i), capacity)
	}

	// Ajouter tunnels : arcs room_out -> room_in
	for _, t := range tunnelsList {
		fromID, ok1 := nameToID[t.Entrance.Name]
		toID, ok2 := nameToID[t.Exit.Name]
		if !ok1 || !ok2 {
			continue // tunnel invalide
		}
		// Tunnel bidirectionnel (si le tunnel est non-orienté)
		g.AddEdge(outID(fromID), inID(toID), 1)
		g.AddEdge(outID(toID), inID(fromID), 1)
	}

	source := inID(nameToID[startRoom.Name])
	sink := outID(nameToID[endRoom.Name])
	return g, source, sink, idToRoom
}
