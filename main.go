package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Pesan struct {
	Status string `json:"status"`
	Message string `json:"message"`
}

func main() {
	//endpointnya 
	http.HandleFunc("/", func (w http.ResponseWriter, r *http.Request)  {
		data := Pesan{
			Status: "Sukses",
			Message: "Hallo! ini adalah REST API pertamaku di golang",
		}

		//headernya
		w.Header().Set("Content-Type", "application/json")
		
		//mengirimkan data
		json.NewEncoder(w).Encode(data)
	})

	fmt.Println("Server Berjalan di http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}