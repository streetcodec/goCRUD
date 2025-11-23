package main
// Things to do : lond config -> db setup -> setup router -> setup server
import (
	"fmt"
	"net/http"
	"../internal/config"
)	

func main() {
	cfg := config.MustLoad()
	fmt.Println(cfg)	


	router := http.NewServerMux()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World"))
	})


	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}

	err := server.ListenAndServe()

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Server started on", cfg.Addr)
}