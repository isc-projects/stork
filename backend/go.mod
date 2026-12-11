module isc.org/stork

go 1.26.12

// It disables the multipath TCP support in the Go runtime to prevent users
// against CVE-2026-98432 - RCE attack via multipath TCP. See the #2787
// ticket in the Stork repository and Go mailing list:
// https://groups.google.com/g/golang-announce/c/PCoQcdxoScw for more details.
//
// It is not a Stork or Golang vulnerability but rather a Linux kernel
// vulnerability. The proper, recommended, and only reliable way to fix it is
// to update the operating system. However, the Stork server may be exposed to
// the Internet, and it is allowed to establish connections to machines with
// Kea and BIND 9 installed that should be treated as critical infrastructure.
// So, any RCE on the Stork server machine may affect DHCP and DNS servers.
//
// This is a temporary workaround until the operating system vendors release
// patches to mitigate the issue and users install those patches. In the
// future, when this attack vector is no longer relevant, this line can be
// removed.
godebug multipathtcp=0

require (
	github.com/Showmax/go-fqdn v1.0.0
	github.com/alecthomas/participle/v2 v2.1.4
	github.com/alexedwards/scs/v2 v2.9.0
	github.com/apparentlymart/go-cidr v1.1.1
	github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2
	github.com/coreos/go-oidc/v3 v3.22.0
	github.com/fsnotify/fsnotify v1.10.1
	github.com/go-ldap/ldap/v3 v3.4.15
	github.com/go-openapi/errors v0.22.9
	github.com/go-openapi/loads v0.26.0
	github.com/go-openapi/runtime v0.34.0
	github.com/go-openapi/spec v1.0.3
	github.com/go-openapi/strfmt v0.28.0
	github.com/go-openapi/swag/cmdutils v0.30.0
	github.com/go-openapi/swag/conv v0.30.0
	github.com/go-openapi/swag/jsonutils v0.30.0
	github.com/go-openapi/swag/netutils v0.30.0
	github.com/go-openapi/swag/stringutils v0.30.0
	github.com/go-openapi/swag/typeutils v0.30.0
	github.com/go-openapi/validate v1.0.5
	github.com/go-pg/migrations/v8 v8.1.0
	github.com/go-pg/pg/v10 v10.15.1
	github.com/go-resty/resty/v2 v2.17.2
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.4
	github.com/jessevdk/go-flags v1.6.1
	github.com/lib/pq v1.12.3
	github.com/miekg/dns v1.1.74
	github.com/nxadm/tail v1.4.11
	github.com/pkg/errors v0.9.1
	github.com/prometheus/client_golang v1.25.0
	github.com/prometheus/client_model v0.6.3
	github.com/prometheus/common v0.74.0
	github.com/shirou/gopsutil/v4 v4.26.11
	github.com/sirupsen/logrus v1.10.2
	github.com/stretchr/testify v1.12.1
	go.uber.org/mock v0.6.0
	golang.org/x/net v0.65.0
	golang.org/x/oauth2 v0.38.0
	golang.org/x/sync v0.25.0
	golang.org/x/sys v0.51.0
	golang.org/x/term v0.49.0
	golang.org/x/text v0.45.0
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb
	google.golang.org/grpc v1.86.0
	google.golang.org/grpc/security/advancedtls v1.0.0
	google.golang.org/protobuf v1.36.12
	gopkg.in/h2non/gock.v1 v1.1.2
)

require (
	github.com/Azure/go-ntlmssp v0.1.1 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/docker/go-units v0.5.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-asn1-ber/asn1-ber v1.5.8 // indirect
	github.com/go-jose/go-jose/v4 v4.1.9 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-openapi/analysis v1.0.3 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/go-yaml v0.0.5 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/runtime/server-middleware v0.34.0 // indirect
	github.com/go-openapi/swag/fileutils v0.30.0 // indirect
	github.com/go-openapi/swag/loading v0.30.0 // indirect
	github.com/go-openapi/swag/mangling v0.30.0 // indirect
	github.com/go-openapi/swag/pools v0.30.0 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.0 // indirect
	github.com/go-pg/zerochecker v0.2.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/h2non/parth v0.0.0-20190131123155-b4df798d6542 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/lufia/plan9stats v0.0.0-20261101121723-be84dd9509a0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/power-devops/perfstat v0.0.0-20260916203055-22a1a467d9f0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/spiffe/go-spiffe/v2 v2.10.0 // indirect
	github.com/tklauser/go-sysconf v0.4.0 // indirect
	github.com/tklauser/numcpus v0.12.0 // indirect
	github.com/tmthrgd/go-hex v0.0.0-20190904060850-447a3041c3bc // indirect
	github.com/vmihailenco/bufpool v0.1.11 // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser v0.1.2 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
	github.com/yusufpapurcu/wmi v1.2.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	gopkg.in/tomb.v1 v1.0.0-20141024135613-dd632973f1e7 // indirect
	mellium.im/sasl v0.3.2 // indirect
)
