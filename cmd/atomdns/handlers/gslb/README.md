# Name

_gslb_ - global software load balancer

# Description

This hanlder provides support for global software load balacing (GSLB), enabling advanced load balancing and
failover mechanisms based on backend health checks and policies. It is particularly useful for managing
geographically distributed services or for ensuring high availability and resilience.

It features the following functionality:

- IPv4 and IPv6 support.
- **Health checks** via HTTP, HTTPS, TCP or ICMP.
- **Selection modes**:
  - **failover**: Routes traffic to the highest-priority available backend.
  - **random**: Distributes traffic randomly across backends.
  - **round robin**: Cycles through backends in sequence.

The configuration for _gslb_ defines a stub zone and then "backends" in that zone. For the backends you define
where they are, that data is used to hand out the best address to clients and a section that defines any health
checks.

# Syntax

```
gslb FILE {
    stagger DURATION
    timeout DURATION
    batch SIZE
    description DESC
    backends MODE {
        BACKEND {
            description DESC
            enable|disable
            location LOC
            priority PRIO
            geoip {
                city
                city/region
                region
                country
                country/eu
                asn
            }
            healthchecks {
                http {
                    url URL
                    expect CODE
                }
                tcp {
                    port PORT
                }
                icmp {
                    ...
                }
            }
        }
    }
}
```

- **FILE** is ponting to a zone file containing the apex of the zone being served, i.e. only the SOA and NS
  and other apex level records are defined.
- **DESC** contains the description of this setup; this serves as documention only. TODO(miek)
- `backends` defines the backends for this zone, these are all the addresses that should be load balanced.
  **BACKEND** should be an IPv4 or IPv6 address and that opens up the configuration for this address.
  - **DESC** is once again used for documention.
  - `enable` or `disable` can be used to stop handing out this record.
  - `location` defines a **LOC** which is a user defined string like `eu-west`.
  - `priority` details the priority **PRIO** which must be a positive integer.
  - the `geoip` block control where this backend lives from the geographical standpoint, see the _geoip_
    handler for what can be set here.
  - and `healthchecks` defines how the backend for this record should be health checked. You can define the
    top-level health check type in this block together with options for that specific check. The checks all
    have a `timeout` **DURATION** and a `attempt` **ATTEMPT** option that define the number of attemps and the
    timeout for each.
    - `http` send a HTTP(s) query, with:
      - `url` that defines the backend **URL** to be used. If the scheme `https://` is used HTTPS is used and
        the port is set to 443 instead of 80.
      - `expect` what status should be returned, defaults to 200, but **CODE** can be set to something else.
    - `tcp` with:
      - `port` **PORT**, define the remote port to connect to.
    - `icmp` with only the shared options.

# Examples

Load the `gslb.example.org` zone from `db.gslb.example.org` and enable GSLB records on it.

```conffile
glsb.example.org {
    gslb db.gslb.example.org {
        stagger 120s
        batch 100
        timeout 3600s
        backends failover {
            172.16.0.10 {
                priority 1
                healthchecks {
                    http {
                        url https://localhost
                    }
                }
            }
            172.16.0.11 {
                priority 2
                healthchecks {
                    http {
                        url https://localhost
                    }
                }
            }
        }
    }
}
```

Where `db.gslb.example.org` would contain

```text
$ORIGIN gslb.example.org.
@       3600    IN      SOA     ns1.example.org. admin.example.org. (
                                2024010101 ; Serial
                                7200       ; Refresh
                                3600       ; Retry
                                1209600    ; Expire
                                3600       ; Minimum TTL
                                )
        3600    IN      NS      ns1
        3600    IN      NS      ns2
```
