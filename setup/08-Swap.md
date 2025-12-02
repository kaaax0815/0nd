# 08-Swap

## Note

This sets up a swap file. This is optional but will help if you run out of ram.

## Steps

### Create swap file

```shell
sudo fallocate -l 5G /mnt/swapfile
sudo chmod 600 /mnt/swapfile
```

This would be a 5GB swap file. You can choose any value you want

### Enable swap file

```shell
sudo mkswap /mnt/swapfile
sudo swapon /mnt/swapfile
```

### Persist swap file

```shell
sudo cp /etc/fstab /etc/fstab.bak
sudo nano /etc/fstab
```

add the following to the end of the file

```txt
/mnt/swapfile swap swap defaults 0 0
```

### Configure swapiness

The swap file should be only used if needed

```shell
sudo nano /etc/sysctl.d/local.conf
```

add the following to the end of the file

```txt
vm.swappiness = 10
```

### Verify swap file

```shell
sudo swapon -s
# or
free -h
```

Reboot after this
