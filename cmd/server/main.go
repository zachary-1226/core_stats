package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"core_stats"
)

func main() {
	h, err := core_stats.NewStatisticsHandler(func(w io.Writer) core_stats.JSONEncoder {
		return json.NewEncoder(w)
	})
	if err != nil {
		log.Fatalln(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/healthz", h)

	log.Println("Zachary 的本地服务已启动，一切正常...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalln(err)
	}
}
