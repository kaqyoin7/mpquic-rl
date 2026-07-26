#!/usr/bin/env bash

# s1-eth1 and s1-eth2 connect to client-eth0 and client-eth1 respectively.
# This shapes server-to-client DASH traffic for the paper-static profile.
tc qdisc add dev s1-eth1 root handle 5:0 hfsc default 1
tc class add dev s1-eth1 parent 5:0 classid 5:1 hfsc sc rate 20Mbit ul rate 20Mbit
tc qdisc add dev s1-eth1 parent 5:1 netem delay 5ms

tc qdisc add dev s1-eth2 root handle 5:0 hfsc default 1
tc class add dev s1-eth2 parent 5:0 classid 5:1 hfsc sc rate 15Mbit ul rate 15Mbit
tc qdisc add dev s1-eth2 parent 5:1 netem delay 77ms
