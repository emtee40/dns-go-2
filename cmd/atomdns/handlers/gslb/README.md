# Name

_gslb_ - global software load balancer

# Description

This handler provides support for global software load balancing (GSLB), enabling advanced load balancing and
failover mechanisms based on backend health checks and policies. Where a backend is defined as service that
has an IP address (or multiple).

It is particularly useful for managing geographically distributed services or for ensuring high availability
and resilience. It features the following functionality:

- **Health checks** via HTTP, HTTPS, TCP or ICMP.
- Multiple **selection modes**.
  - `failover`: Routes traffic to the highest-priority available backend.
  - `random`: Distributes traffic randomly across backends.
  - `round robin`: Cycles through backends in sequence.

The configuration for _gslb_ defines "backends". For each backend you define where they are, that data is used
to hand out the best address(es to clients and a section that defines the health checks.

# Syntax

```
gslb {
    stagger DURATION
    timeout DURATION
    batch SIZE
    description DESC
    backends MODE {
        BACKEND [NAME] {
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

- **DESC** contains the description of this setup; this serves as documentation only. If can be queried
  via a TXT record on the zone's apex.
- `backends` defines the backends for this zone, these are all the addresses that should be load balanced.
  **BACKEND** should be an IPv4 or IPv6 address and that opens up the configuration for this address. If
  **NAME** is given it is the owner name of the record, if there is none, that record fall in the apex.
  - **DESC** is once again used for documentation, also put out as TXT record.
  - `enable` or `disable` can be used to stop handing out this record.
  - `location` defines a **LOC** which is a user defined string like `eu-west`.
  - `priority` details the priority **PRIO** which must be a positive integer.
  - the `geoip` block control where this backend lives from the geographical standpoint, see the _geoip_
    handler for what can be set here.
  - and `healthchecks` defines how the backend for this record should be health checked. You can define the
    top-level health check type in this block together with options for that specific check. The checks all
    have a `timeout` **DURATION** and a `attempt` **ATTEMPT** option that define the number of attempts and the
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
    gslb {
        stagger 120s
        batch 100
        timeout 3600s
        backends failover {
            172.16.0.10 www {
                priority 1
                healthchecks {
                    http {
                        url https://localhost
                    }
                }
            }
            172.16.0.11 www {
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

# TODO

Defined apex zone records, mostly nameservers.
