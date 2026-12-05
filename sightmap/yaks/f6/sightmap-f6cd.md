---
id: sightmap-f6cd
title: Component queries lack positional/nth selection for repeated containers with no id
status: dead
type: idea
priority: 3
created: '2026-09-01T22:52:11Z'
parent: sightmap-5a89
---

When a repeated container has no query-matchable discriminator (jetblue FlightCard: role-less, no stable id, flight_no only via Child.prop), there is no way to address a SPECIFIC instance by query — e.g. 'the 3rd FlightCard' or 'FlightCard:nth(3) FareOption[cabin=Main]'. This blocks a real select_fare(flight, cabin) tool: FareOption[label*=Main] matches all 10 cards' Main fares. Consider a positional/nth axis in component queries (or an index the runtime can pass), as the fallback discriminator when a container exposes no stable per-instance attribute. Surfaced dogfooding sightkick tools against a jetblue.com corpus.

#### 2026-09-01T23:15:46Z

Largely MOOT for the jetblue case: at runtime flight_no DOES populate (' B6 123' via textContent fallback), so FlightCard[flight_no*='B6 123'] FareOption[cabin='Main'] resolves at runtime once a3c7/grammar parity land. Positional/nth only needed for a container with NO extractable text anywhere. Downgrading; slaughter unless a real text-less case appears.