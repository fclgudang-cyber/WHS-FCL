package logging

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net"
	"regexp"
	"strings"

	"net/url"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tx7do/go-utils/geoip"
	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/trans"

	"github.com/mileusna/useragent"
	"github.com/tx7do/go-utils/geoip/geolite"
	"github.com/tx7do/go-utils/jwtutil"

	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"
	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/jwt"
)

var ipClient, _ = geolite.NewClient()

// extractAuthToken extracts user information from a JWT token
func extractAuthToken(htr *http.Transport) *authenticationV1.UserTokenPayload {
	authToken := htr.RequestHeader().Get(HeaderKeyAuthorization)
	if len(authToken) == 0 {
		return nil
	}

	jwtToken := strings.TrimPrefix(authToken, "Bearer ")

	claims, err := jwtutil.ParseJWTPayload(jwtToken)
	if err != nil {
		log.Errorf("extractAuthToken ParseJWTPayload failed: %v", err)
		return nil
	}

	ut, err := jwt.NewUserTokenPayloadWithJwtMapClaims(claims)
	if err != nil {
		log.Errorf("extractAuthToken NewUserTokenPayloadWithJwtMapClaims failed: %v", err)
		return nil
	}

	return ut
}

// getClientRealIP gets the client's real IP
func getClientRealIP(request *http.Request) string {
	if request == nil {
		return ""
	}

	// First check the X-Forwarded-For header.
	// Since it can record IP addresses throughout the proxy chain, it is suitable for multi-level proxy setups.
	// When a request passes through multiple proxy servers, the X-Forwarded-For field can fully record the
	// original client IP address and the IP addresses of all proxy servers.
	// Note:
	// The outermost Nginx is configured with: proxy_set_header X-Forwarded-For $remote_addr; this overwrites
	// the IP to prevent spoofing.
	// Inner Nginx instances are configured with: proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
	xff := request.Header.Get(HeaderKeyXForwardedFor)
	if xff != "" {
		// The value of the X-Forwarded-For field is a comma-separated list of IP addresses.
		// Generally, the first IP address is the original client IP (although it can be spoofed).
		ips := strings.Split(xff, ",")

		for _, ip := range ips {
			// Trim whitespace
			ip = strings.TrimSpace(ip)
			// Check whether it is a valid IP address
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}

	// Next check the reverse proxy's X-Real-IP header.
	// It is typically used only by reverse proxy servers and records only the original client IP address.
	// It is not suitable for multi-level proxies, because each proxy server overwrites the X-Real-IP field
	// with the latest client IP address.
	xri := request.Header.Get(HeaderKeyXRealIP)
	if xri != "" {
		if net.ParseIP(xri) != nil {
			return xri
		}
	}

	return getIPFromRemoteAddr(request.RemoteAddr)
}

func getIPFromRemoteAddr(hostAddress string) string {
	// Check if the host address contains a port
	if strings.Contains(hostAddress, ":") {
		// Attempt to split the host address into host and port
		host, _, err := net.SplitHostPort(strings.TrimSpace(hostAddress))
		if err == nil {
			// Validate the host as an IP address
			if net.ParseIP(host) != nil {
				return host
			}
		}
	}
	// Validate the host address as an IP address
	if net.ParseIP(hostAddress) != nil {
		return hostAddress
	}
	return ""
}

// getRequestId gets the request ID
func getRequestId(request *http.Request) string {
	if request == nil {
		return ""
	}

	// First check the X-Request-ID header.
	// This is a common custom header used to identify requests.
	// For example, in a microservices architecture, when a request is sent from a frontend app to
	// multiple backend microservices, each microservice can obtain the same request identifier from
	// the X-Request-ID field, making it easy to trace the request across service nodes.
	xri := request.Header.Get(HeaderKeyXRequestID)
	if xri != "" {
		return xri
	}

	// Next check the X-Correlation-ID header.
	// Similar to X-Request-ID, it is used to correlate a series of related requests or transactions.
	// For example, in a complex business flow with multiple sub-requests, X-Correlation-ID can be used
	// to track the relationships between the sub-requests throughout the flow.
	xci := request.Header.Get(HeaderKeyXCorrelationID)
	if xci != "" {
		return xci
	}

	// Request ID from Function Compute
	xfcri := request.Header.Get(HeaderKeyXFcRequestID)
	if xfcri != "" {
		return xfcri
	}

	return id.NewGUIDv4(false)
}

// getClientID gets the client ID
func getClientID(request *http.Request, userToken *authenticationV1.UserTokenPayload) string {
	if request == nil {
		return ""
	}

	// We can define a custom header called X-Client-ID.
	xci := request.Header.Get(HeaderKeyXClientIP)
	if xci != "" {
		return xci
	}

	// It is also possible to get the client ID from the JWT token.
	if userToken != nil {
		return userToken.GetClientId()
	}

	return ""
}

// getStatusCode maps an error to a status code
func getStatusCode(err error) (uint32, string, bool) {
	// 1. Informational responses (100–199)
	// 2. Successful responses (200–299)
	// 3. Redirection messages (300–399)
	// 4. Client error responses (400–499)
	// 5. Server error responses (500–599)
	if se := errors.FromError(err); se != nil {
		return uint32(se.Code), se.Reason, se.Code < 400
	} else {
		return 200, "", true
	}
}

// printUserAgent prints User-Agent information
func printUserAgent(strUserAgent string) {
	ua := useragent.Parse(strUserAgent)

	fmt.Println("User-Agent", ua)
	fmt.Println()
	fmt.Println(ua.String)
	fmt.Println(strings.Repeat("=", len(ua.String)))
	fmt.Println("Name:", ua.Name, "v", ua.Version)
	fmt.Println("OS:", ua.OS, "v", ua.OSVersion)
	fmt.Println("Device:", ua.Device)

	if ua.Mobile {
		fmt.Println("(Mobile)")
	}
	if ua.Tablet {
		fmt.Println("(Tablet)")
	}
	if ua.Desktop {
		fmt.Println("(Desktop)")
	}
	if ua.Bot {
		fmt.Println("(Bot)")
	}
	if ua.URL != "" {
		fmt.Println(ua.URL)
	}
}

var reUsername = regexp.MustCompile(`"username"\s*:\s*"([^"]+)"`)

// parseUsernameFromBytes parses the username from the request body
func parseUsernameFromBytes(body []byte) (string, error) {
	if m := reUsername.FindSubmatch(body); m != nil {
		return string(m[1]), nil
	}
	if values, err := url.ParseQuery(string(body)); err == nil {
		if u := values.Get("username"); u != "" {
			return u, nil
		}
	}
	return "", fmt.Errorf("username not found")
}

// extractUsernameFromRequest extracts the username from an HTTP request
func extractUsernameFromRequest(r *http.Request) (username string, err error) {
	if r == nil {
		return "", fmt.Errorf("nil request")
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	_ = r.Body.Close()
	// Restore the body so subsequent processing is unaffected
	r.Body = io.NopCloser(bytes.NewReader(body))

	if username, err = parseUsernameFromBytes(body); err == nil {
		return username, nil
	}

	if values, err := url.ParseQuery(string(body)); err == nil {
		//fmt.Println("extractUsernameFromRequest Unmarshal Query", err)
		return values.Get("username"), nil
	}

	return "", err
}

// clientIpToLocation gets the geographic location of a client IP
func clientIpToLocation(ip string) *geoip.Result {
	res, err := ipClient.Query(ip)
	if err != nil {
		return nil
	}
	return &res
}

// tokenHash returns the SHA-256 hexadecimal digest of a token for audit storage (avoiding plaintext)
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// generateECDSAKeyPair generates an ECDSA key pair (secp256r1 curve)
func generateECDSAKeyPair() (*ecdsa.PrivateKey, *ecdsa.PublicKey, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate ECDSA key failed: %w", err)
	}
	return privateKey, &privateKey.PublicKey, nil
}

// encodeDER converts ECDSA r and s into a DER-formatted byte array (standard signature fields)
func encodeDER(r, s *big.Int) ([]byte, error) {
	// DER format rule: 0x30 + total length + 0x02 + r length + r value + 0x02 + s length + s value
	rBytes := r.Bytes()
	sBytes := s.Bytes()

	// Ensure r/s are positive integers (pad with a zero prefix)
	if len(rBytes) > 0 && rBytes[0]&0x80 != 0 {
		rBytes = append([]byte{0x00}, rBytes...)
	}
	if len(sBytes) > 0 && sBytes[0]&0x80 != 0 {
		sBytes = append([]byte{0x00}, sBytes...)
	}

	// Concatenate the DER bytes
	der := make([]byte, 0)
	der = append(der, 0x30)                              // sequence tag
	der = append(der, byte(2+len(rBytes)+2+len(sBytes))) // total length
	der = append(der, 0x02)                              // integer tag (r)
	der = append(der, byte(len(rBytes)))                 // r length
	der = append(der, rBytes...)
	der = append(der, 0x02)              // integer tag (s)
	der = append(der, byte(len(sBytes))) // s length
	der = append(der, sBytes...)

	return der, nil
}

// fillDeviceInfo fills in device information
func fillDeviceInfo(htr *http.Transport, ut *authenticationV1.UserTokenPayload) (info *auditV1.DeviceInfo) {
	info = &auditV1.DeviceInfo{}

	userAgent := htr.RequestHeader().Get(HeaderKeyUserAgent)
	ua := useragent.Parse(userAgent)
	info.UserAgent = trans.Ptr(ua.String)

	var deviceName string
	if ua.Device != "" {
		deviceName = ua.Device
	} else {
		if ua.Desktop {
			deviceName = "PC"
		}
	}
	info.ClientName = trans.Ptr(deviceName)

	if ua.Desktop {
		info.DeviceType = trans.Ptr(auditV1.DeviceInfo_DESKTOP)
	} else if ua.Tablet {
		info.DeviceType = trans.Ptr(auditV1.DeviceInfo_TABLET)
	} else if ua.Mobile {
		info.DeviceType = trans.Ptr(auditV1.DeviceInfo_MOBILE)
	} else if ua.Bot {
		info.DeviceType = trans.Ptr(auditV1.DeviceInfo_BOT)
	} else {
		info.DeviceType = trans.Ptr(auditV1.DeviceInfo_OTHER)
	}

	info.BrowserVersion = trans.Ptr(ua.Version)
	info.BrowserName = trans.Ptr(ua.Name)

	info.OsName = trans.Ptr(ua.OS)
	info.OsVersion = trans.Ptr(ua.OSVersion)

	info.Platform = trans.Ptr(detectPlatformFromUA(userAgent))

	info.ClientId = trans.Ptr(getClientID(htr.Request(), ut))

	return
}

// fillGeoLocation fills in geographic location information
func fillGeoLocation(clientIp string) (info *auditV1.GeoLocation) {
	info = &auditV1.GeoLocation{}

	result := clientIpToLocation(clientIp)
	if result == nil {
		return
	}

	info.CountryCode = trans.Ptr(result.Country)
	info.Province = trans.Ptr(result.Province)
	info.City = trans.Ptr(result.City)
	info.Isp = trans.Ptr(result.ISP)

	return
}

// isPrivateIP checks whether an IP belongs to common private or link-local ranges
func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return false
	}
	cidrs := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"::1/128",
		"fc00::/7",
	}
	for _, c := range cidrs {
		_, n, _ := net.ParseCIDR(c)
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

const (
	PlatformAndroidApp = "AndroidApp"
	PlatformiOSApp     = "iOSApp"

	PlatformDesktopWindows = "DesktopWindows"
	PlatformDesktopMac     = "DesktopMac"
	PlatformDesktopLinux   = "DesktopLinux"

	PlatformWeb = "Web"

	PlatformOther = "Other"
)

// detectPlatformFromUA heuristically determines the platform type from the UA string.
// Note: used only as a supplement; prefer client-reported fields (platform/os_name).
func detectPlatformFromUA(ua string) string {
	if ua == "" {
		return PlatformOther
	}
	s := strings.ToLower(strings.TrimSpace(ua))

	// Native Android app indicators
	if strings.Contains(s, "okhttp") || strings.Contains(s, "dalvik") || strings.Contains(s, "; wv") ||
		strings.Contains(s, " ;wv") || strings.Contains(s, "build/") {
		return PlatformAndroidApp
	}
	// Package name pattern (com.xxx) with "android"
	if strings.Contains(s, "android") {
		if regexp.MustCompile(`\bcom\.[a-z0-9_.]+`).MatchString(s) || strings.Contains(s, "wv") {
			return PlatformAndroidApp
		}
	}

	// Native iOS indicators
	if strings.Contains(s, "iphone") || strings.Contains(s, "ipad") || strings.Contains(s, "ipod") ||
		strings.Contains(s, "cfnetwork") || strings.Contains(s, "darwin") || strings.Contains(s, "cpu iphone os") {
		return PlatformiOSApp
	}

	// Native/hybrid desktop apps (e.g., Electron, nwjs, desktop)
	if strings.Contains(s, "electron") || strings.Contains(s, "nwjs") || strings.Contains(s, "node.js") || strings.Contains(s, "nodejs") ||
		strings.Contains(s, "desktop") || strings.Contains(s, "appname") {
		// Distinguish the desktop OS using OS keywords in the UA
		if strings.Contains(s, "windows nt") || strings.Contains(s, "win64") || strings.Contains(s, "win32") || strings.Contains(s, "windows") {
			return PlatformDesktopWindows
		}
		if strings.Contains(s, "macintosh") || strings.Contains(s, "mac os x") || strings.Contains(s, "darwin") {
			return PlatformDesktopMac
		}
		if strings.Contains(s, "x11") || strings.Contains(s, "linux") || strings.Contains(s, "ubuntu") || strings.Contains(s, "debian") || strings.Contains(s, "fedora") {
			return PlatformDesktopLinux
		}
		// If no OS keyword is present directly, try inferring from common identifiers
		if strings.Contains(s, "win") || strings.Contains(s, "windows") {
			return PlatformDesktopWindows
		}
		if strings.Contains(s, "mac") || strings.Contains(s, "os x") {
			return PlatformDesktopMac
		}
		if strings.Contains(s, "linux") || strings.Contains(s, "x11") {
			return PlatformDesktopLinux
		}
		// Still undetermined: treat as desktop with an unknown OS
		return PlatformOther
	}

	// Common web browser detection (Mozilla + desktop/mobile OS and no obvious native app markers)
	if strings.Contains(s, "mozilla") && (strings.Contains(s, "windows nt") || strings.Contains(s, "macintosh") ||
		strings.Contains(s, "x11") || strings.Contains(s, "linux") || strings.Contains(s, "android") || strings.Contains(s, "iphone")) {
		// Exclude obvious native app markers
		if !strings.Contains(s, "okhttp") && !strings.Contains(s, "dalvik") && !strings.Contains(s, "cfnetwork") && !strings.Contains(s, "electron") {
			return PlatformWeb
		}
	}

	return PlatformOther
}
