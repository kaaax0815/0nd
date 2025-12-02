# 06-NTP

## Note

This sets up NTP to your local timezone

## Steps

### Verify timezone

```shell
timedatectl
```

If the time zone is already configured you don't have to do anything

### List timezones

```shell
timedatectl list-timezones
```

### Change timezone

Replace `Europe/Berlin` with your timezone

```shell
sudo timedatectl set-timezone Europe/Berlin
```
