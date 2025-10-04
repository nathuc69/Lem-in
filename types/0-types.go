package types

type Room struct {
	Name  string
	X, Y  int
	Links []*Tunnel
}

type Tunnel struct {
	Name     string
	Entrance *Room
	Exit     *Room
}

type Ant struct {
	ID       int
	Path     []*Room
	Position int // index dans le Path
}

/////////////////////////////////////////////////////////////////////////////////////////

// arête orientée du graph/network = tunnel/tuyau/branche
type Edge struct {
	To, Rev, Capacity, Flow int
	/*To     // vers quel sommet va cette arête. Si on est en room_out(A), alors 'To' = room_in(B)
	  Rev      // index de l'arête inverse dans Adj[To]. Quand on envoie du flot dans une arête, on doit aussi mettre à jour l’arête inverse (pour pouvoir "annuler" du flot si besoin)
	  Capacity // capacité maximale
	  Flow     // flux actuel*/
}

// Graph se définit comme une liste d’adjacences : pour chaque sommet, ses arêtes sortantes
type Graph struct {
	Adj [][]Edge // Adj[u] est une slice d'arêtes qui partent du sommet 'u'
}

/*Supposons un graphe avec 2 sommets 0 et 1, et une arête 0->1 de capacité 5.
On ajoute aussi l’arête inverse 1->0 de capacité 0.
Dans Adj[0], on a : [Edge{To:1, Rev:0, Capacity:5}]
Dans Adj[1], on a : [Edge{To:0, Rev:0, Capacity:0}]
Ainsi :
Adj[0][0] est l’arête 0->1
Adj[1][0] est l’arête inverse 1->0*/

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

/////////////////////////////////////////////////////////////////////////////////////////

/*Room/Tunnel = plan de la fourmilière (utile pour l’affichage, la simulation, la lecture du fichier).
Graph/Edge = réseau de tuyaux abstrait (utile pour calculer le flot maximum).
Les deux représentations sont différentes (niveau métier simulation, niveau algo de flot), mais elles se parlent via 'idToRoom'*/
