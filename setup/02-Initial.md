# 02-Initial

## Note

This sets up some basic things on the server

Follow [01-Local.md](01-Local.md) to connect to the server

This sets up the local user `bernd`, you can change this to your own preference

If you setup VM.Standard.E2.1.Micro you have to follow [08-Swap.md](08-Swap.md) first

## Steps

### Switch to root

If you are using Oracle Linux

```shell
sudo su -
```

### Change root password

```shell
passwd
```

### Add user

```shell
adduser bernd
passwd bernd
```

### Add user to sudo

```shell
usermod -aG wheel bernd
```

### Switch to user

```shell
su - bernd
```

### Install updates

```shell
sudo dnf upgrade
```

### Install common packages

```shell
sudo dnf install epel-release
sudo dnf install htop nano # yum-utils policycoreutils-python-utils
```
