package main

import (
	"context"
	"errors"
	"flag"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/cybozu-go/etcdutil"
	"github.com/cybozu-go/log"
	"go.universe.tf/netboot/dhcp4"
	"golang.org/x/sync/errgroup"
	"sigs.k8s.io/yaml"

	"github.com/cybozu-go/sabakan/v3"
	"github.com/cybozu-go/sabakan/v3/dhcpd"
	"github.com/cybozu-go/sabakan/v3/metrics"
	"github.com/cybozu-go/sabakan/v3/models/etcd"
	"github.com/cybozu-go/sabakan/v3/web"
)

const (
	cryptsetupEnv = "SABAKAN_CRYPTSETUP"
)

var (
	flagHTTP              = flag.String("http", defaultListenHTTP, "<Listen IP>:<Port number>")
	flagHTTPS             = flag.String("https", defaultListenHTTPS, "<Listen IP>:<Port number>")
	flagMetrics           = flag.String("metrics", defaultListenMetrics, "<Listen IP>:<Port number>")
	flagDHCPBind          = flag.String("dhcp-bind", defaultDHCPBind, "bound ip addresses and port for dhcp server")
	flagIPXEPath          = flag.String("ipxe-efi-path", defaultIPXEPath, "path to ipxe.efi")
	flagDataDir           = flag.String("data-dir", defaultDataDir, "directory to store files")
	flagAdvertiseURL      = flag.String("advertise-url", "", "public URL of this server")
	flagAdvertiseURLHTTPS = flag.String("advertise-url-https", "", "public URL of this server(https)")
	flagAllowIPs          = flag.String("allow-ips", strings.Join(defaultAllowIPs, ","), "comma-separated IPs allowed to change resources")
	flagPlayground        = flag.Bool("enable-playground", false, "enable GraphQL playground")

	flagEtcdEndpoints  = flag.String("etcd-endpoints", strings.Join(etcdutil.DefaultEndpoints, ","), "comma-separated URLs of the backend etcd endpoints")
	flagEtcdPrefix     = flag.String("etcd-prefix", defaultEtcdPrefix, "etcd prefix")
	flagEtcdTimeout    = flag.String("etcd-timeout", etcdutil.DefaultTimeout, "dial timeout to etcd")
	flagEtcdUsername   = flag.String("etcd-username", "", "username for etcd authentication")
	flagEtcdPassword   = flag.String("etcd-password", "", "password for etcd authentication")
	flagEtcdTLSCA      = flag.String("etcd-tls-ca", "", "path to CA bundle used to verify certificates of etcd servers")
	flagEtcdTLSCert    = flag.String("etcd-tls-cert", "", "path to my certificate used to identify myself to etcd servers")
	flagEtcdTLSKey     = flag.String("etcd-tls-key", "", "path to my key used to identify myself to etcd servers")
	flagSabakanTLSCert = flag.String("server-cert", defaultServerCertFile, "path to server TLS certificate of sabakan")
	flagSabakanTLSKey  = flag.String("server-key", defaultServerKeyFile, "path to server TLS key of sabakan")

	flagConfigFile = flag.String("config-file", "", "path to configuration file")
)

func main() {
	flag.Parse()
	log.DefaultLogger().SetFormatter(log.JSONFormat{})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := subMain(ctx)
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		return
	}
	if err != nil {
		log.ErrorExit(err)
	}
}

func findCryptSetup() string {
	p := os.Getenv(cryptsetupEnv)
	if p != "" {
		return p
	}
	p, err := filepath.EvalSymlinks("/proc/self/exe")
	if err != nil {
		return ""
	}
	p, err = filepath.Abs(p)
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "sabakan-cryptsetup")
}

func subMain(ctx context.Context) error {
	cfg := newConfig()
	if *flagConfigFile == "" {
		cfg.AdvertiseURL = *flagAdvertiseURL
		cfg.AdvertiseURLHTTPS = *flagAdvertiseURLHTTPS
		cfg.AllowIPs = strings.Split(*flagAllowIPs, ",")
		cfg.DHCPBind = *flagDHCPBind
		cfg.DataDir = *flagDataDir
		cfg.IPXEPath = *flagIPXEPath
		cfg.ListenHTTP = *flagHTTP
		cfg.ListenHTTPS = *flagHTTPS
		cfg.Playground = *flagPlayground
		cfg.ListenMetrics = *flagMetrics

		cfg.Etcd.Endpoints = strings.Split(*flagEtcdEndpoints, ",")
		cfg.Etcd.Prefix = *flagEtcdPrefix
		cfg.Etcd.Timeout = *flagEtcdTimeout
		cfg.Etcd.Username = *flagEtcdUsername
		cfg.Etcd.Password = *flagEtcdPassword
		cfg.Etcd.TLSCAFile = *flagEtcdTLSCA
		cfg.Etcd.TLSCertFile = *flagEtcdTLSCert
		cfg.Etcd.TLSKeyFile = *flagEtcdTLSKey
		cfg.ServerCertFile = *flagSabakanTLSCert
		cfg.ServerKeyFile = *flagSabakanTLSKey
	} else {
		data, err := os.ReadFile(*flagConfigFile)
		if err != nil {
			return err
		}
		err = yaml.Unmarshal(data, cfg)
		if err != nil {
			return err
		}
	}

	if !filepath.IsAbs(cfg.DataDir) {
		return errors.New("data-dir must be an absolute path")
	}
	if cfg.AdvertiseURL == "" {
		return errors.New("advertise-url must be specified")
	}
	advertiseURL, err := url.Parse(cfg.AdvertiseURL)
	if err != nil {
		return err
	}
	if cfg.AdvertiseURLHTTPS == "" {
		return errors.New("advertise-url-https must be specified")
	}
	advertiseURLHTTPS, err := url.Parse(cfg.AdvertiseURLHTTPS)
	if err != nil {
		return err
	}

	c, err := etcdutil.NewClient(cfg.Etcd)
	if err != nil {
		return err
	}
	defer c.Close()

	model := etcd.NewModel(c, cfg.DataDir, advertiseURL)

	// update schema
	sv, err := model.Schema.Version(ctx)
	if err != nil {
		return err
	}
	if sv != sabakan.SchemaVersion {
		err = model.Schema.Upgrade(ctx)
		if err != nil {
			return err
		}
	}

	cryptsetupPath := findCryptSetup()
	allowedIPs, err := parseAllowIPs(cfg.AllowIPs)
	if err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(ctx)

	// Model
	ch := make(chan struct{})
	g.Go(func() error {
		return model.Run(ctx, ch)
	})

	// waiting the driver gets ready
	<-ch

	// DHCP
	g.Go(func() error {
		conn, err := dhcp4.NewConn(cfg.DHCPBind)
		if err != nil {
			return err
		}
		dhcpServer := dhcpd.Server{
			Handler: dhcpd.DHCPHandler{Model: model, MyURL: advertiseURL},
			Conn:    conn,
		}
		return dhcpServer.Serve(ctx)
	})

	// HTTP
	counter := metrics.NewCounter()
	webServer := web.NewServer(model, cfg.IPXEPath, cryptsetupPath, advertiseURL, advertiseURLHTTPS, allowedIPs, cfg.Playground, counter, false)
	s := &http.Server{
		Addr:        cfg.ListenHTTP,
		Handler:     webServer,
		ReadTimeout: 30 * time.Second,
	}
	startHTTPServer(g, ctx, s, s.ListenAndServe)

	// HTTPS API
	webServerHTTPS := web.NewServer(model, cfg.IPXEPath, cryptsetupPath, advertiseURL, advertiseURLHTTPS, allowedIPs, cfg.Playground, counter, true)
	ss := &http.Server{
		Addr:        cfg.ListenHTTPS,
		Handler:     webServerHTTPS,
		ReadTimeout: 30 * time.Second,
	}
	startHTTPServer(g, ctx, ss, func() error {
		return ss.ListenAndServeTLS(
			cfg.ServerCertFile, cfg.ServerKeyFile,
		)
	})

	// Metrics
	collector := metrics.NewCollector(&model)
	metricsHandler := metrics.GetHandler(collector)
	mux := http.NewServeMux()
	mux.Handle("/metrics", metricsHandler)

	ms := &http.Server{
		Addr:        cfg.ListenMetrics,
		Handler:     web.WithAccessLog(mux),
		ReadTimeout: 30 * time.Second,
	}
	startHTTPServer(g, ctx, ms, ms.ListenAndServe)

	return g.Wait()
}

func parseAllowIPs(ips []string) ([]*net.IPNet, error) {
	nets := make([]*net.IPNet, len(ips))
	for i, cidr := range ips {
		if !strings.Contains(cidr, "/") {
			cidr += "/32"
		}
		_, ipnet, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, err
		}
		nets[i] = ipnet
	}
	return nets, nil
}

func startHTTPServer(g *errgroup.Group, ctx context.Context, srv *http.Server, serve func() error) {
	g.Go(func() error {
		err := serve()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})

	g.Go(func() error {
		<-ctx.Done()

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Warn("unclean HTTP shutdown", map[string]any{
				log.FnError: err,
			})
			return err
		}
		return nil
	})
}
