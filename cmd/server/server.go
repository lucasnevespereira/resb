package server

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/lucasnevespereira/resb/internal/api"
	"github.com/lucasnevespereira/resb/internal/chrome"
	"github.com/lucasnevespereira/resb/internal/render"
	"github.com/lucasnevespereira/resb/ui"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Starts a server to use app as an API",
	Long:  "Starts the API on port 9000, or on $PORT when it is set.",
	RunE: func(cmd *cobra.Command, args []string) error {
		renderer, err := render.New(ui.FS, chrome.NewPrinter())
		if err != nil {
			return err
		}
		port := os.Getenv("PORT")
		if port == "" {
			port = "9000"
		}
		srv := &http.Server{
			Addr:              ":" + port,
			Handler:           api.Handler(renderer),
			ReadHeaderTimeout: 10 * time.Second,
		}
		log.SetFlags(log.LstdFlags)
		log.Printf("resb API running on port %s", port)
		return srv.ListenAndServe()
	},
}

func Cmd() *cobra.Command {
	return serverCmd
}
