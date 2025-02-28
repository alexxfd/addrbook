package serve

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"

	"tools/log"

	"golang.org/x/sync/errgroup"
)

func RunHttpService(
	ctx context.Context,
	servicePort uint16,
	handler http.Handler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     handler,
		TLSConfig:   tlsCfg,
	}

	errgrp.Go(func() error {
		var err error
		if srv.TLSConfig != nil {
			log.Debugf("%s starting with TLS", srv.Addr)
			err = srv.ListenAndServeTLS("", "")
		} else {
			log.Debugf("%s starting", srv.Addr)
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP-server %s running error: %s%w", srv.Addr, err)
			return err
		}

		return nil
	})

	errgrp.Go(func() error {
		<-ctx.Done()

		ctx, cancelTimeout := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancelTimeout()

		if err := srv.Shutdown(ctx); err != nil {
			log.Errorf("HTTP-server %s shutdown failed: %w", srv.Addr, err)
			if errClose := srv.Close(); errClose != nil {
				log.Errorf("HTTP-server %s close failed: %w", srv.Addr, err)
			}

			return err
		}

		log.Debugf("%s stopper was finished", srv.Addr)
		return nil
	})
}

const (
	defaultShutdownTimeout = 30 * time.Second
)
