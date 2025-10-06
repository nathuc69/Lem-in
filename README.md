# lem-in


## Usage

- To run the regular CLI program, using the data of a 'file.txt' file:

```bash
go run . file
```

---

- To run the visualizer, which is a web page displayed a JS animation:

```bash
go run . file visual
```
this created data in an 'output.json', that the visualizer processes.
Then launch the go server to start the webpage, on port :8084:
```bash
go run visu/server.go
=> http://localhost:8084/index.html
```

## Goal

This Golang project aims to code a digital version of an ant farm, with tunnels and rooms.

A number of 'n' ants are positioned on one side, the startRoom, and need to find the quickest way to get to the exit on the other side, the endRoom.

It reads data from a '.txt' file (describing the ants and the colony) given in the arguments.

Upon successfully finding the quickest path, the 'lem-in' simulation displays the content of the file passed as argument and each move the ants make from room to room.

