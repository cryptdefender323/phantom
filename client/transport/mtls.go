package transport


import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
)

const (
	kb = 1024
	mb = kb * 1024
	gb = mb * 1024

	ClientMaxReceiveMessageSize = (2 * gb) - 1

	defaultTimeout = time.Duration(10 * time.Second)
)

type TokenAuth struct {
	token string
}

type multiplayerDialStrategy int

const (
	multiplayerDialDirect multiplayerDialStrategy = iota
	multiplayerDialWireGuard
)

const (
	connectStatusGRPCMTLS              = "grpc/mtls"
	connectStatusWireGuard             = "wireguard"
	connectStatusGRPCMTLSOverWireGuard = "grpc/mtls over wireguard"
)

type ConnectStatusFn func(string)

func (t TokenAuth) GetRequestMetadata(ctx context.Context, in ...string) (map[string]string, error) {
	return map[string]string{
		"Authorization": "Bearer " + t.token,
	}, nil
}

func (TokenAuth) RequireTransportSecurity() bool {
	return true
}

func MTLSConnect(config *assets.ClientConfig) (rpcpb.PhantomRPCClient, *grpc.ClientConn, error) {
	return MTLSConnectWithStatus(config, nil)
}

func MTLSConnectWithStatus(config *assets.ClientConfig, statusFn ConnectStatusFn) (rpcpb.PhantomRPCClient, *grpc.ClientConn, error) {
	strategy, err := selectMultiplayerDialStrategy(config)
	if err != nil {
		return nil, nil, err
	}

	switch strategy {
	case multiplayerDialWireGuard:
		return wireGuardMTLSConnect(config, statusFn)
	default:
		return directMTLSConnect(config, statusFn)
	}
}

func selectMultiplayerDialStrategy(config *assets.ClientConfig) (multiplayerDialStrategy, error) {
	if config == nil {
		return multiplayerDialDirect, errors.New("client config is required")
	}

	switch getMultiplayerConnectMode() {
	case MultiplayerConnectEnableWG:
		if err := validateWireGuardConfig(config); err != nil {
			return multiplayerDialDirect, err
		}
		return multiplayerDialWireGuard, nil
	default:
		return multiplayerDialDirect, nil
	}
}

func directMTLSConnect(config *assets.ClientConfig, statusFn ConnectStatusFn) (rpcpb.PhantomRPCClient, *grpc.ClientConn, error) {
	notifyConnectStatus(statusFn, connectStatusGRPCMTLS)
	options, err := newMTLSDialOptions(config)
	if err != nil {
		return nil, nil, err
	}
	return dialRPCClient(fmt.Sprintf("%s:%d", config.LHost, config.LPort), options, nil)
}

func notifyConnectStatus(statusFn ConnectStatusFn, status string) {
	if statusFn != nil {
		statusFn(status)
	}
}

func newMTLSDialOptions(config *assets.ClientConfig) ([]grpc.DialOption, error) {
	tlsConfig, err := getTLSConfig(config.CACertificate, config.Certificate, config.PrivateKey)
	if err != nil {
		return nil, err
	}
	transportCreds := credentials.NewTLS(tlsConfig)
	callCreds := credentials.PerRPCCredentials(TokenAuth{token: config.Token})
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(transportCreds),
		grpc.WithPerRPCCredentials(callCreds),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(ClientMaxReceiveMessageSize)),
	}

	if kp, ok := getKeepaliveParams(); ok {
		options = append(options, grpc.WithKeepaliveParams(kp))
	}
	return options, nil
}

func dialRPCClient(target string, options []grpc.DialOption, closer connectionCloser) (rpcpb.PhantomRPCClient, *grpc.ClientConn, error) {
	connection, err := grpc.NewClient(target, options...)
	if err != nil {
		if closer != nil {
			_ = closer.Close()
		}
		return nil, nil, err
	}
	registerConnCloser(connection, closer)

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	for {
		state := connection.GetState()
		if state == connectivity.Idle {
			connection.Connect()
		}
		if state == connectivity.Ready {
			break
		}
		if !connection.WaitForStateChange(ctx, state) {
			_ = CloseGRPCConnection(connection)
			return nil, nil, ctx.Err()
		}
	}

	return rpcpb.NewPhantomRPCClient(connection), connection, nil
}

func getTLSConfig(caCertificate string, certificate string, privateKey string) (*tls.Config, error) {

	certPEM, err := tls.X509KeyPair([]byte(certificate), []byte(privateKey))
	if err != nil {
		log.Printf("Cannot parse client certificate: %v", err)
		return nil, err
	}

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM([]byte(caCertificate))

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{certPEM},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			return RootOnlyVerifyCertificate(caCertificate, rawCerts)
		},
	}
	return tlsConfig, nil
}

func RootOnlyVerifyCertificate(caCertificate string, rawCerts [][]byte) error {
	roots := x509.NewCertPool()
	ok := roots.AppendCertsFromPEM([]byte(caCertificate))
	if !ok {
		log.Printf("Failed to parse root certificate")
		os.Exit(3)
	}

	cert, err := x509.ParseCertificate(rawCerts[0])
	if err != nil {
		log.Printf("Failed to parse certificate: %v", err)
		return err
	}

	options := x509.VerifyOptions{
		Roots: roots,
	}
	if options.Roots == nil {
		panic("no root certificate")
	}
	if _, err := cert.Verify(options); err != nil {
		log.Printf("Failed to verify certificate: %v", err)
		return err
	}

	return nil
}
