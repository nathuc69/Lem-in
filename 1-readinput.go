package main

import (
	"bufio"
	"fmt"
	"lem-in/types"
	"os"
	"strconv"
	"strings"
)

// *MARK: ReadInput
func ReadInput(path string) ([]*types.Room, []*types.Tunnel, *types.Room, *types.Room, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	defer file.Close()

	var roomsList []*types.Room
	roomsMap := make(map[string]*types.Room)
	//clé: nom d'une salle (string) ; valeur: pointeur vers cette salle (*Room)
	//objet temporaire pour cibler une salle (*Room) par son nom
	coordsSeen := make(map[string]bool)
	tunnelsSeen := make(map[string]bool)

	var startRoom, endRoom *types.Room
	var tunnelsList []*types.Tunnel
	var antsNumber int

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, empty file")
	}

	// Récupérer le nombre de fourmis
	firstLine := strings.TrimSpace(scanner.Text())
	antsNumber, err = strconv.Atoi(firstLine)
	if err != nil {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid 🐜 number: %v", err)
	}

	isStartRoom := false
	isEndRoom := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Ignorer lignes vides
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			if line == "##start" { // identifier startRoom
				isStartRoom = true
				continue
			}
			if line == "##end" { // identifier endRoom
				isEndRoom = true
				continue
			}
			continue // sinon c'est un commentaire quelconque "#", on l'ignore
		}

		parts := strings.Fields(line)

		// Identifier une salle:
		if len(parts) == 3 {
			name := parts[0]
			x, errX := strconv.Atoi(parts[1])
			y, errY := strconv.Atoi(parts[2])
			if errX != nil || errY != nil {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid room coordinates: %q", name)
			}

			// Vérif doublons----------------------------
			if _, exists := roomsMap[name]; exists {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, duplicate room name: %s", name)
			}
			coordKey := fmt.Sprintf("%d,%d", x, y)
			if coordsSeen[coordKey] {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, duplicate room coordinates: %s", coordKey)
			}
			coordsSeen[coordKey] = true //---------------

			room := &types.Room{Name: name, X: x, Y: y}

			/* chaque salle est injectée dans la liste des salles,
			et dans le tableau des salles*/
			roomsList = append(roomsList, room)
			roomsMap[name] = room

			if isStartRoom {
				startRoom = room
				isStartRoom = false
			}
			if isEndRoom {
				endRoom = room
				isEndRoom = false
			}
			continue
		}

		// Identifier un tunnel: A-B
		/*if strings.Count(line, "-") == 1 && !strings.Contains(line, " ") {
			bookends := strings.Split(line, "-")
			if len(bookends) == 2 && bookends[0] != "" && bookends[1] != "" {
				roomA := roomsMap[bookends[0]] //j'utilise le tableau des salles pour viser une salle par son nom
				roomB := roomsMap[bookends[1]]
				if roomA != nil && roomB != nil {
					tunnel := &types.Tunnel{
						Name: fmt.Sprintf("%s-%s", roomA.Name, roomB.Name),
						//sinon: Name: strconv.Itoa(roomA.Name) + "-" + strconv.Itoa(roomB.Name)
						Entrance: roomA,
						Exit:     roomB,
					}
					tunnelsList = append(tunnelsList, tunnel)
				}
			} else {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid 'tunnel' format: %q", line)
			}
		} else if strings.Contains(line, "-") {
			return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid 'tunnel' format: %q", line)
		}*/

		if strings.Count(line, "-") == 1 && !strings.Contains(line, " ") {
			bookends := strings.Split(line, "-")
			if len(bookends) != 2 {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid tunnel: %q", line)
			}
			a, b := bookends[0], bookends[1]
			roomA, okA := roomsMap[a]
			roomB, okB := roomsMap[b]
			if !okA || !okB {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, tunnel references unknown room: %q", line)
			}
			if a == b {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, self-link detected: %q", line)
			}

			key1 := a + "-" + b
			key2 := b + "-" + a
			if tunnelsSeen[key1] || tunnelsSeen[key2] {
				return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, duplicate tunnel: %q", line)
			}
			tunnelsSeen[key1] = true

			tunnel := &types.Tunnel{
				Name:     fmt.Sprintf("%s-%s", a, b),
				Entrance: roomA,
				Exit:     roomB,
			}
			tunnelsList = append(tunnelsList, tunnel)
			continue
		}
		// Sinon → format invalide
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, unrecognized line: %q", line)
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, nil, nil, 0, err
	}

	if startRoom == nil || endRoom == nil {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, missing start or end room")
	}
	if len(roomsList) == 0 {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, no rooms defined")
	}
	if len(tunnelsList) == 0 {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, no tunnels defined")
	}
	if antsNumber <= 0 {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, invalid number of ants: %d", antsNumber)
	}
	// Vérification de connectivité
	if !pathExists(startRoom, endRoom, tunnelsList) {
		return nil, nil, nil, nil, 0, fmt.Errorf("ERROR: invalid data format, no path between start and end")
	}

	return roomsList, tunnelsList, startRoom, endRoom, antsNumber, nil
}

// BFS simple pour vérifier la connectivité entre start et end
// *MARK: pathExists
func pathExists(start, end *types.Room, tunnels []*types.Tunnel) bool {
	visited := make(map[*types.Room]bool)
	queue := []*types.Room{start}
	visited[start] = true

	adj := make(map[*types.Room][]*types.Room)
	for _, t := range tunnels {
		adj[t.Entrance] = append(adj[t.Entrance], t.Exit)
		adj[t.Exit] = append(adj[t.Exit], t.Entrance) // graphe non orienté
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == end {
			return true
		}
		for _, neigh := range adj[cur] {
			if !visited[neigh] {
				visited[neigh] = true
				queue = append(queue, neigh)
			}
		}
	}
	return false
}

// Affichage des input pour debug /////////////////////////////////////
/*func main() {
	path := "./test/test0.txt"
	roomsList, tunnelsList, startRoom, endRoom, antsNumber, err := ReadInput(path)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Printf("antsNumber: %d\n", antsNumber)
	fmt.Printf("startRoom: %s\n", startRoom)
	fmt.Printf("endRoom: %s\n", endRoom)

	fmt.Println(roomsList)
	fmt.Println(tunnelsList)
}*/
