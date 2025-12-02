# 01-Local

## Note

This part of the guide is on your own machine

If you are using Windows some commands or paths may be different

The default user on Oracle Linux is `opc` and on netcup it's `root`

## Steps

### Setup user and ssh

### Add server to ssh config

Edit `~/.ssh/config`

```txt
Host server
        HostName x.x.x.x
        User root
        Port 22
```

### Add ssh key to root user

```shell
ssh-copy-id server
```

### Login using config

```shell
ssh server
```
