# 93-DNS

## Note

This is only relevant if you have problems with DNS.

## Steps

### Check DNS resolution

```shell
ping google.com
```

If it fails, check `/etc/resolv.conf` to see if there are valid nameservers listed.

```shell
cat /etc/resolv.conf
```

If there are no valid nameservers, you can set them using NetworkManager.

If there are no IPv6 nameservers, you should probably follow [94-IPv6](94-IPv6.md).

### Set DNS using NetworkManager

```shell
nmcli connection show
```

If you see both `eth0` and `cloud-init eth0`, you need to delete the latter.

```shell
sudo nmcli connection delete "cloud-init eth0"
```
