# 03-SSH-Keys

## Note

This sets up SSH Public Key Authentication

Follow [02-Initial.md](02-Initial.md) to login to the new user

If you do not have an ssh key yet, you should create one. There are good tutorials online on how to do that.

Even better would be to use a hardware security key like a Yubikey with a GPG authenticate subkey.

## Steps

### Setup ssh folders

```shell
mkdir .ssh
chmod 700 .ssh
cd .ssh/
touch authorized_keys
chmod 600 authorized_keys
```

### Add ssh keys

```shell
nano authorized_keys
// Paste your ssh keys
```

## Local Steps

Open your `~/.ssh/config` on your local machine and change `User` to the new user created in [02-Initial.md](02-Initial.md)

## Steps on Oracle

### Delete opc user

```shell
sudo userdel -r opc
```
