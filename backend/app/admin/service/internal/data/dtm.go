package data

import (
	"github.com/dtm-labs/dtmdriver"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc/resolver/discovery"

	"google.golang.org/grpc/resolver"

	_ "github.com/Mikdad-Force/Ghost/pkg/dtmdriver-kratos"
	dtmdriverKratos "github.com/Mikdad-Force/Ghost/pkg/dtmdriver-kratos"
)

func NewDtmDriver(rr registry.Discovery) {
	// Register the Kratos gRPC resolver to dynamically resolve service addresses for communication with the DTM service
	resolver.Register(discovery.NewBuilder(rr, discovery.WithInsecure(true)))

	// Activate the Kratos DTM Driver
	_ = dtmdriver.Use(dtmdriverKratos.Name)

	log.Infof("DTM Driver '%s' is registered and activated.", dtmdriver.GetDriver().GetName())
}
