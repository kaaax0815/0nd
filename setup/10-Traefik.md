# 10-Traefik

## Note

This sets up Traefik, a reverse proxy

If you use docker this guide will not work

## Steps

### Create traefik folder

```shell
sudo mkdir /etc/containers/systemd/traefik
```

### Setup traefik

#### Container definitions

```ini
# /etc/containers/systemd/traefik/traefik.container
```

#### Env file

```env
# /etc/containers/systemd/traefik/traefik.env (chmod 600)
```

#### Network

```ini
# /etc/containers/systemd/traefik/traefik.network
```

#### Socket activation

```ini
# /etc/systemd/system/traefikweb.socket
```

```ini
# /etc/systemd/system/traefikwebsecure.socket
```

#### Traefik configuration

Create `/etc/containers/volumes/traefik/acme.json` with `chmod 600`

After first start make secure only the wildcard domain exists as a certificate

```yml
# /etc/containers/systemd/traefik/config/traefik.yml (replace $email$)
```

```yml
# /etc/containers/systemd/traefik/config/dynamic/middlewares.yml
# /etc/containers/systemd/traefik/config/dynamic/routes.yml
# /etc/containers/systemd/traefik/config/dynamic/tls.yml
```

To make a container work with traefik use these labels

```env
Network=traefik.network
Label="traefik.enable=true"
Label="traefik.http.routers.$container$.rule=Host(`$container$.crimson.example.com`)"
Label="traefik.http.routers.$container$.entrypoints=websecure"
Label="traefik.http.routers.$container$.service=$container$"
Label="traefik.http.services.$container$.loadbalancer.server.port=$port$"
```

replace `$container$` and `$port$` with your chosen subdomain and the port the container listens on

### Start

```shell
sudo systemctl daemon-reload
sudo systemctl enable --now traefikweb.socket
sudo systemctl enable --now traefikwebsecure.socket
sudo systemctl start traefik
```

### Configure firewalld

```shell
sudo firewall-cmd --permanent --new-service=traefik
sudo firewall-cmd --permanent --service=traefik --add-port=80/tcp
sudo firewall-cmd --permanent --service=traefik --add-port=443/tcp
sudo firewall-cmd --permanent --service=traefik --add-port=443/udp
sudo firewall-cmd --permanent --zone=public --add-service=traefik
sudo firewall-cmd --reload
```
