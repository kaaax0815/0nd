# 09-Podman

## Note

This sets up Podman, a container runtime. I am running rootful Podman as its better for using privileged ports

You can use Docker if you prefer, but I try to avoid it as its nftables and ipv6 support is lacking

## Steps

### Install podman

```shell
sudo dnf install podman
sudo systemctl enable --now podman.socket
```

### Make sure you use iptables-nft

```shell
iptables
```

it should be something like `iptables v1.8.10 (nf_tables)` and not `iptables v1.8.10 (legacy)`

```shell
sudo dnf install iptables-nft
sudo update-alternatives --config iptables
```
