# 11-Shell

## Note

This sets up the shell environment. This is optional, but makes your home directory cleaner and more organized.

## Steps

### Install zsh

```shell
sudo dnf install zsh
```

### Set zsh as default shell

```shell
# sudo dnf install util-linux-user
chsh -s $(which zsh)
```

### Setup zsh

```shell
# ~/.zshenv
```

```shell
source .zshenv
mkdir -p $ZDOTDIR
rm .zcompdump .bash_history .bash_logout .bash_profile .bashrc .histfile .lesshst .zshrc
```

```shell
# ~/.config/zsh/.zshrc
```
