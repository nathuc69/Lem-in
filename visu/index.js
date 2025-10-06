const canvas = document.getElementById("lemInDisplay");
const ctx = canvas.getContext("2d");

// Charger le JSON généré par BuildExport
fetch("output.json")
.then(res => res.json())
.then(data => startVisualizer(data));

function toCanvasCoords(r) {
  return { x: r.x * 60 + 40, y: r.y * 60 + 40 };
}

function startVisualizer(data) {
	const rooms = {};
	data.rooms.forEach(r => rooms[r.id] = r);

	const links = data.links;
	const turns = data.turns;
	const startRoom = data.startRoom;
	const endRoom   = data.endRoom;

	// Position initiale des fourmis (toutes au start)
	const ants = {};
	const start = toCanvasCoords(startRoom);
	turns.flat().forEach(move => {
		if (!ants[move.ant]) {
			ants[move.ant] = { 
				x: start.x, 
				y: start.y, 
				target: start
			};
		}
	});

	let turnIndex = 0;
	let t = 0; // interpolation 0..1

	function drawRooms() {
		ctx.fillStyle = "#fff";
		ctx.strokeStyle = "#000";
		ctx.lineWidth = 3;
		ctx.font = "12px sans-serif";
		for (const r of Object.values(rooms)) {
			const {x, y} = toCanvasCoords(r);
			ctx.beginPath();
			ctx.arc(x, y, 25, 0, Math.PI*2);

			if (r.id === startRoom.id) ctx.fillStyle = "lightgreen";
			else if (r.id === endRoom.id) ctx.fillStyle = "lightcoral";
			else ctx.fillStyle = "#fff";

			ctx.fill();
			ctx.stroke();
			ctx.fillStyle = "#000";
			ctx.fillText(r.id, x-5, y+5);
		}
	}

	function drawLinks() {
		ctx.strokeStyle = "#888";
		ctx.lineWidth = 5;
		for (const l of links) {
			const a = toCanvasCoords(rooms[l.from]);
			const b = toCanvasCoords(rooms[l.to]);
			ctx.beginPath();
			ctx.moveTo(a.x, a.y);
			ctx.lineTo(b.x, b.y);
			ctx.stroke();
		}
	}

	function drawAnts() {
		ctx.fillStyle = "red";
		for (const antId in ants) {
			const ant = ants[antId];
			ctx.beginPath();
			ctx.arc(ant.x, ant.y, 12, 0, Math.PI*2);
			ctx.fill();
		}
	}

	function updateAnts() {
		if (turnIndex >= turns.length) return;

		const moves = turns[turnIndex];

		// Si c'est le début du tour, préparer from/target
		if (t === 0) {
			moves.forEach(move => {
			const ant = ants[move.ant];
			ant.from = { x: ant.x, y: ant.y };
			ant.target = toCanvasCoords(rooms[move.room]);
			});
		}

		// Mise à jour du compteur
		document.getElementById("turn-counter").textContent =
		`Tour : ${turnIndex + 1} / ${turns.length}`;

		//avancer l'interpolation
		t += 0.03; // = "vitesse"

		if (t >= 1) {
			// Fin du tour → fixer les positions et passer au suivant
			moves.forEach(move => {
				const ant = ants[move.ant];
				ant.x = ant.target.x;
				ant.y = ant.target.y;
			});
			turnIndex++;
			t = 0;

			} else {
			// Interpolation entre from et target
				moves.forEach(move => {
					const ant = ants[move.ant];
					ant.x = ant.from.x + (ant.target.x - ant.from.x) * t;
					ant.y = ant.from.y + (ant.target.y - ant.from.y) * t;
				});
			}
	}


	function loop() {
		ctx.clearRect(0,0,canvas.width,canvas.height);
		drawLinks();
		drawRooms();
		updateAnts();
		drawAnts();
		requestAnimationFrame(loop);
	}

	loop();
}