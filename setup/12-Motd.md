# 12-Motd

## Note

This sets up a dynamic message of the day

This is optional and only because I find the motd from ubuntu to be very helpful

## Steps

### Setup motd

```shell
sudo nano /etc/pam.d/sshd
```

add the following line to the end of the file

```txt
session    optional     pam_exec.so stdout /usr/local/bin/motd
```

### Create motd script

```shell
# /usr/local/bin/motd
```

TODO: script
TODO: /etc/motd updater?
