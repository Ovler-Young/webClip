package api

import "testing"

func TestPublicOnly(t *testing.T) {
	allowed := []string{"1.1.1.1:443", "100.128.0.1:80", "[2606:4700:4700::1111]:443"}
	refused := []string{
		"127.0.0.1:80", "0.0.0.0:80", "10.0.0.1:80", "172.17.0.1:80", "192.168.1.1:80",
		"169.254.169.254:80", "100.64.0.1:80", "224.0.0.1:80", "255.255.255.255:80",
		"[::1]:80", "[::]:80", "[::ffff:127.0.0.1]:80", "[fd00::1]:80", "[fe80::1%eth0]:80", "[ff02::1]:80",
	}
	for _, a := range allowed {
		if err := publicOnly("tcp", a, nil); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
	for _, a := range refused {
		if publicOnly("tcp", a, nil) == nil {
			t.Errorf("%s: allowed", a)
		}
	}
}
