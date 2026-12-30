package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// listenFixed listens on addr and no other port, for a server that must not move: nsgo dev's with -strict-port, and nsgo serve's. On macOS and the BSDs a listener on every interface binds beside one on a single address, since Go sets SO_REUSEADDR, and the URL the server prints would then reach the other server; so on every interface it first checks loopback and the machine's own addresses are free. It checks before it listens, as on Linux its own listener would hold those addresses. Port 0 takes any free port.
func listenFixed(addr *net.TCPAddr) (*net.TCPListener, error) {
	if addr.Port != 0 && (addr.IP == nil || addr.IP.IsUnspecified()) {
		if err := localAddressesInUse(addr.Port); err != nil {
			return nil, err
		}
	}
	return net.ListenTCP("tcp", addr)
}

// heldBy is ", held by name (pid N)," naming the process listening on port, for the error of a server that cannot take it, or "" when the platform cannot tell.
func heldBy(port int) string {
	if holder := portHolder(port); holder != "" {
		return ", held by " + holder + ","
	}
	return ""
}

// loopbackInUse returns the error of listening on port at 127.0.0.1 or ::1 when another socket holds it there, or nil; a machine without IPv6 fails the second for another reason, which does not count.
func loopbackInUse(port int) error {
	return addressesInUse(port, []struct{ network, host string }{{"tcp4", "127.0.0.1"}, {"tcp6", "::1"}})
}

// localAddressesInUse reports when port is held on loopback or on one of the machine's own unicast addresses. A listener on a single address does not stop Listen on every interface, so the check has to try those addresses itself.
func localAddressesInUse(port int) error {
	return addressesInUse(port, localListenAddresses())
}

func addressesInUse(port int, addrs []struct{ network, host string }) error {
	for _, a := range addrs {
		ln, err := net.Listen(a.network, net.JoinHostPort(a.host, strconv.Itoa(port)))
		if err == nil {
			ln.Close()
		} else if errors.Is(err, syscall.EADDRINUSE) {
			return err
		}
	}
	return nil
}

// localListenAddresses lists loopback and each unicast address of this machine that a TCP listener can bind.
func localListenAddresses() []struct{ network, host string } {
	addrs := []struct{ network, host string }{{"tcp4", "127.0.0.1"}, {"tcp6", "::1"}}
	ifaces, err := net.InterfaceAddrs()
	if err != nil {
		return addrs
	}
	seen := map[string]bool{"127.0.0.1": true, "::1": true}
	for _, iface := range ifaces {
		ipNet, ok := iface.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() || ipNet.IP.IsUnspecified() || ipNet.IP.IsMulticast() {
			continue
		}
		ip := ipNet.IP
		network := "tcp6"
		if v4 := ip.To4(); v4 != nil {
			ip = v4
			network = "tcp4"
		}
		host := ip.String()
		if seen[host] {
			continue
		}
		seen[host] = true
		addrs = append(addrs, struct{ network, host string }{network, host})
	}
	return addrs
}

// portHolder names the process listening on TCP port on this machine, as "name (pid N)", for the error of a server that cannot take it, or "" when the platform cannot tell: lsof on macOS and Linux, which on Linux may miss another user's processes, and netstat with tasklist on Windows.
func portHolder(port int) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if runtime.GOOS == "windows" {
		out, err := exec.CommandContext(ctx, "netstat", "-ano").Output()
		if err != nil {
			return ""
		}
		pid := netstatListener(out, port)
		if pid == "" {
			return ""
		}
		out, _ = exec.CommandContext(ctx, "tasklist", "/FI", "PID eq "+pid, "/FO", "CSV", "/NH").Output()
		return tasklistHolder(out, pid)
	}
	// lsof exits 1 when nothing listens, and prints what it found even when it cannot read every process.
	out, _ := exec.CommandContext(ctx, "lsof", "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpc").Output()
	return lsofHolder(out)
}

// lsofHolder reads lsof -Fpc's output: the first process's p (its ID) and c (its command) fields.
func lsofHolder(out []byte) string {
	var pid, name string
	for line := range strings.Lines(string(out)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		switch line[0] {
		case 'p':
			if pid != "" {
				return holderName(name, pid)
			}
			pid = line[1:]
		case 'c':
			name = line[1:]
		}
	}
	return holderName(name, pid)
}

// netstatListener finds in netstat -ano's output the ID of the process listening on TCP port: a TCP line whose local address ends in the port and whose foreign address is unset, as netstat writes a listener's whatever its language calls the state.
func netstatListener(out []byte, port int) string {
	suffix := ":" + strconv.Itoa(port)
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 5 || f[0] != "TCP" || !strings.HasSuffix(f[1], suffix) || (f[2] != "0.0.0.0:0" && f[2] != "[::]:0") {
			continue
		}
		if _, err := strconv.Atoi(f[4]); err == nil {
			return f[4]
		}
	}
	return ""
}

// tasklistHolder reads tasklist /FO CSV /NH's line for pid, whose first field is the image name.
func tasklistHolder(out []byte, pid string) string {
	records, _ := csv.NewReader(bytes.NewReader(out)).ReadAll()
	for _, r := range records {
		if len(r) > 1 && r[1] == pid {
			return holderName(r[0], pid)
		}
	}
	return holderName("", pid)
}

// holderName writes a process as "name (pid N)", or "pid N" without its name, "" without either.
func holderName(name, pid string) string {
	switch {
	case pid == "":
		return ""
	case name == "":
		return "pid " + pid
	}
	return name + " (pid " + pid + ")"
}
