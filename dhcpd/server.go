package dhcpd

import (
	"context"

	"github.com/cybozu-go/log"
	"go.universe.tf/netboot/dhcp4"
	"golang.org/x/sync/errgroup"
)

// Server is DHCP4 server.
type Server struct {
	Handler Handler
	Conn    *dhcp4.Conn
}

// Serve runs until context is canceled.
//
// Once ctx is canceled, s.Conn will be closed.
func (s Server) Serve(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		<-ctx.Done()
		return s.Conn.Close()
	})

	for {
		pkt, intf, err := s.Conn.RecvDHCP()
		if err != nil {
			if ctx.Err() != context.Canceled {
				log.Error("RecvDHCP returns an error, exiting", map[string]any{
					log.FnError: err.Error(),
				})
			}
			break
		}
		if intf == nil {
			log.Error("received DHCP packet with no interface information (this is a violation of dhcp4.Conn's contract, please file a bug)", nil)
			continue
		}
		log.Info("dhcp: received", getPacketLog(pkt, intf))
		log.Debug("dhcp: options", getOptionsLog(pkt))

		wrappedIntf := nativeInterface{intf}

		g.Go(func() error {
			resp, err := s.Handler.ServeDHCP(ctx, pkt, wrappedIntf)
			switch err {
			case errNotChosen, errNoRecord, errNoAction:
				// do nothing
				return nil
			case errUnknownMsgType:
				// already logged
				return nil
			case nil:
				// continue to SendDHCP
			default:
				log.Error("handler returns an error", map[string]any{
					log.FnError: err.Error(),
				})
				return nil
			}

			log.Info("dhcp: sending", getPacketLog(resp, intf))
			log.Debug("dhcp: options", getOptionsLog(resp))
			err = s.Conn.SendDHCP(resp, intf)
			if err != nil {
				log.Error("SendDHCP returns an error", map[string]any{
					log.FnError: err.Error(),
				})
			}
			return nil
		})
	}

	return g.Wait()
}
