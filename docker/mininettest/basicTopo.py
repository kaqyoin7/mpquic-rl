import os

from mininet.topo import Topo
from mininet.cli import CLI
from mininet.net import Mininet
from mininet.node import OVSBridge, Host


def setup_environment():
    net = Mininet(topo=DoubleConnTopo(), switch=OVSBridge, controller=None)
    server = net.get("server")
    client = net.get("client")
    s1 = net.get("s1")

    server.setIP("10.0.0.20", intf="server-eth0")
    client.setIP("10.0.0.1", intf="client-eth0")
    client.setIP("10.0.0.2", intf="client-eth1")

    client.cmd("./scripts/routing.bash")

    profile = os.environ.get("MPQUIC_TOPOLOGY", "default")
    if profile == "default":
        client.cmd("./scripts/tc_client.bash")
        s1.cmd("./scripts/tc_s1.bash")
    elif profile == "paper-static":
        # Section 5.2 of the paper: a 20 Mbps / 5 ms path and a
        # 15 Mbps / 77 ms path, without packet loss.
        client.cmd("./scripts/tc_paper_static_client.bash")
        s1.cmd("./scripts/tc_paper_static_s1.bash")
    else:
        raise ValueError("unknown MPQUIC_TOPOLOGY profile: %s" % profile)

    return net


class DoubleConnTopo(Topo):

    def build(self):
        client = self.addHost("client")
        server = self.addHost("server")
        s1 = self.addSwitch('s1')
        self.addLink(s1, client)
        self.addLink(s1, client)
        self.addLink(s1, server)


if __name__ == '__main__':
    NET = setup_environment()
    NET.start()
    CLI(NET)
    NET.stop()
