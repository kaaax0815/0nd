# 04-SSH-Config

## Note

This sets up the SSH configuration for the server

You have to have public key authentication set up, follow [03-SSH-Keys.md](03-SSH-Keys.md) to set it up

## Steps

### Backup ssh config

```shell
sudo cp /etc/ssh/sshd_config /etc/ssh/sshd_config.bak
```

### Configure ssh server

#### Open ssh config

```shell
sudo nano /etc/ssh/sshd_config
```

#### Edit ssh config

Uncomment and change `Port` to your liking
Uncomment and change `PermitRootLogin` from `prohibit-password` to `no`
Uncomment and change `PasswordAuthentication` from `yes` to `no`
Uncomment and change `ClientAliveInterval` from `0` to `60`

Make sure there are no duplicate entries for the values you changed at e.g. the end of the file

#### Open redhat ssh config

```shell
sudo nano /etc/ssh/sshd_config.d/50-redhat.conf
```

#### Edit redhat ssh config

Comment out `GSSAPIAuthentication`
Comment out `X11Forwarding`

#### Update selinux

If you changed to port you have to update selinux (replace `$new_port` with the new port)

```shell
sudo semanage port -a -t ssh_port_t -p tcp $new_port
```

#### Disable firewall for now

```shell
sudo systemctl stop firewalld.service
```

Can error out if you are not using firewalld

#### Reload sshd

```shell
sudo systemctl reload sshd
```

## Local steps

### Login with new port

Open your `~/.ssh/config` on your local machine and change `Port` to the new port

## Oracle Steps

### Allow port

In the OCI Dashboard enable the new port in the security list
