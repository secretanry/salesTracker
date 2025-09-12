package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/wb-go/wbf/ginext"

	"base/modules/config"
	"base/routing"
)

type Server struct {
	Serv *http.Server
}

func (s *Server) Init(errChan chan error) error {
	engine := ginext.New()

	engine.Use(ginext.Logger())
	engine.Use(ginext.Recovery())

	routing.Mount(engine)

	addr := fmt.Sprintf("0.0.0.0:%d", config.GetConfig().AppPort)
	s.Serv = &http.Server{
		Addr:    addr,
		Handler: engine,
	}
	go func() {
		if err := s.Serv.ListenAndServe(); err != nil {
			errChan <- err
		}
	}()
	return nil
}

func (s *Server) SuccessfulMessage() string {
	return fmt.Sprintf("Server successfully started on address %s", s.Serv.Addr)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Serv.Shutdown(ctx)
}
