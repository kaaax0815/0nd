# options
setopt HIST_SAVE_NO_DUPS
unsetopt BEEP

# aliases

alias ls='ls --color=auto'
alias l='ls -l'
alias ll='ls -lahF'
alias lls='ls -lahFtr'
alias la='ls -A'
alias lc='ls -CF'

# keymap

bindkey -e

bindkey -- "${terminfo[kdch1]}" delete-char
bindkey    "^[[H"               beginning-of-line
bindkey    "^[[F"               end-of-line

# compinstall

zstyle :compinstall filename "$ZDOTDIR/.zshrc"

autoload -Uz compinit
compinit

# prefix history search
autoload -U up-line-or-beginning-search
autoload -U down-line-or-beginning-search
zle -N up-line-or-beginning-search
zle -N down-line-or-beginning-search
bindkey "^[[A" up-line-or-beginning-search
bindkey "^[[B" down-line-or-beginning-search