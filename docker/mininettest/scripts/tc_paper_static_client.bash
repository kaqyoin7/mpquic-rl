#!/usr/bin/env bash

# Paper Section 5.2 profile. eth0 is the fast path and eth1 is the slow path.
# Shape client egress as well so ACKs and requests experience the same path
# conditions as server-to-client data.
tc qdisc add dev client-eth0 root handle 5:0 hfsc default 1
tc class add dev client-eth0 parent 5:0 classid 5:1 hfsc sc rate 20Mbit ul rate 20Mbit
tc qdisc add dev client-eth0 parent 5:1 netem delay 5ms

tc qdisc add dev client-eth1 root handle 5:0 hfsc default 1
tc class add dev client-eth1 parent 5:0 classid 5:1 hfsc sc rate 15Mbit ul rate 15Mbit
tc qdisc add dev client-eth1 parent 5:1 netem delay 77ms
