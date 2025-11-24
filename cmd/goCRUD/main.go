package main
// Things to do : lond config -> db setup -> setup router -> setup server
import (
	"fmt"
	"net/http"
	"github.com/streetcodec/goCRUD/internal/config"
)	

func main() {
	cfg := config.MustLoad()
	//fmt.Println(cfg)	


	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World"))
	})


	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}
	
    fmt.Printf("Server started at %s", cfg.Addr)

	err := server.ListenAndServe()

	if err != nil {
		fmt.Println(err)
	}

	
}