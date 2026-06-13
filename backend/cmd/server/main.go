package main

import (
	"log"
	"net/http"

	"potrero-online-backend/internal/ws"
)

func main() {
	manager := ws.NewRoomManager()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWs(manager, w, r)
	})

	port := ":8080"
	log.Printf("Potrero Online Backend corriendo en el puerto %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("[Fatal] El servidor colapsó:", err)
	}
}
