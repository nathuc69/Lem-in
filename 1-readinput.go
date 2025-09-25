package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadInput(path string) ([]*Room, []*Tunnel, *Room, *Room, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	defer file.Close()

	var roomsList []*Room
	roomsMap := make(map[string]*Room)
	//clé: nom d'une salle (string) ; valeur: pointeur vers cette salle (*Room)
	//objet temporaire pour cibler une salle (*Room) par son nom
	var startRoom, endRoom *Room
	var tunnelsList []*Tunnel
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
			room := &Room{Name: name, X: x, Y: y}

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
		if strings.Count(line, "-") == 1 && !strings.Contains(line, " ") {
			bookends := strings.Split(line, "-")
			if len(bookends) == 2 && bookends[0] != "" && bookends[1] != "" {
				roomA := roomsMap[bookends[0]] //j'utilise le tableau des salles pour viser une salle par son nom
				roomB := roomsMap[bookends[1]]
				if roomA != nil && roomB != nil {
					tunnel := &Tunnel{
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
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, nil, nil, 0, err
	}

	return roomsList, tunnelsList, startRoom, endRoom, antsNumber, nil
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
