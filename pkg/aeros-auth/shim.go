package aerosauth

const ShimTokenPath = "/token/"

type AerosShim struct {
	Url  string
	Path string
}

type AerosShimToken struct {
	Token string `json:"token"`
}

func getShimPath(service string) string {
	switch service {
	case "ContextBroker":
		return ShimTokenPath + "cb"
	case "hlo":
		return ShimTokenPath + "hlo"
	// FIXME
	case ServicePortalNotifications:
		return ShimTokenPath + "cb"
	case "portal":
		return ShimTokenPath + "cb"
	default:
		return ShimTokenPath
	}
}
