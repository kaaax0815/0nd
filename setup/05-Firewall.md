# 05-Firewall

## Note

This sets up firewalld

This can be skipped on Oracle Cloud Infrastructure as it has its own firewall.

## Steps

### Add and allow ssh profile

#### Create SSH profile

Replace `$new_port` with the new port you set in [04-SSH-Config.md](04-SSH-Config.md)

```shell
sudo firewall-offline-cmd --new-service=custom-ssh
sudo firewall-offline-cmd --service=custom-ssh --add-port=$new_port/tcp
```

#### Allow rule

```shell
sudo firewall-offline-cmd --zone=public --add-service=custom-ssh
sudo firewall-offline-cmd --zone=public --remove-service-from-zone=ssh
```

### Enable firewalld

```shell
sudo systemctl start firewalld.service
```

### Remove unnecessary services

```shell
sudo firewall-cmd --permanent --zone=public --remove-service=cockpit
sudo firewall-cmd --permanent --zone=public --remove-service=dhcpv6-client
```

### Verify firewalld

```shell
sudo firewall-cmd --reload
sudo firewall-cmd --list-all
```
