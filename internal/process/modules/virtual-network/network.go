package virtualnetwork

import "net/netip"

func (v *VirtualNetwork) GetSubnet() (netip.Prefix, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()

	for addr := v.Network.Addr().Next(); v.Network.Contains(addr); addr = addr.Next() {
		// Последний адрес подсети — broadcast, его не выдаём.
		if !v.Network.Contains(addr.Next()) {
			break
		}

		_, ok := v.Subnets[addr]
		if ok {
			continue
		}

		v.Subnets[addr] = struct{}{}

		return netip.PrefixFrom(addr, v.Network.Bits()), true
	}

	return netip.Prefix{}, false
}

func (v *VirtualNetwork) ReleaseSubnet(subnet netip.Prefix) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.Subnets, subnet.Addr())
}
