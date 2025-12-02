# 07-Hostname

## Note

This sets up the hostname and instructs you to setup rDNS and DNS

## Steps

### Verify hostname

```shell
hostnamectl
```

If the hostname is already configured you may only need to configure rDNS and DNS

### Change hostname

You can find some inspiration for hostnames here: <https://mnx.io/blog/a-proper-server-naming-scheme/> or <https://namingschemes.com/Main_Page>

So the hostname would look like this

```txt
<unique-name.<domain>.<tld>
crimson.example.com
```

```shell
sudo hostnamectl set-hostname crimson.example.com
```

### Change hosts file

```shell
sudo nano /etc/hosts
```

Add the following line or make sure it is correct (replace `$PUBLIC_IP` with your public IP)

```txt
$PUBLIC_IP crimson.example.com crimson
```

### Change rDNS

Go into your server panel and change the rDNS record of your IPv4 and IPv6 addresses to the new hostname

### Change DNS

Go into your DNS panel and point the hostname to both your IPv4 and IPv6 addresses

If you want to differentiate services with subdomains later add a wildcard too
