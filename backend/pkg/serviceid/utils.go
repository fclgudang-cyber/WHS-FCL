package serviceid

// NewDiscoveryName builds a service discovery name
func NewDiscoveryName(serviceName string) string {
	return ProjectName + "/" + serviceName
}

// MakeDiscoveryAddress builds a service discovery address
func MakeDiscoveryAddress(serviceName string) string {
	return "discovery:///" + serviceName
}
