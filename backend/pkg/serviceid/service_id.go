package serviceid

const (
	AdminService = "admin-service" // admin (backend) service
	AppService   = "app-service"   // frontend service

	CoreService = "core-service" // core service

	DTMService = "dtm-service" // DTM service
)

var (
	DtmServiceAddress = MakeDiscoveryAddress(DTMService)
)
