FROM ubuntu:22.04

ARG DEBIAN_FRONTEND="noninteractive"
ARG DEBCONF_NOWARNINGS="yes"

RUN apt-get clean && apt-get -y --allow-releaseinfo-change update && apt-get install -y \
    locales \
    curl \
    wget \
    ca-certificates \
    software-properties-common \
    git \
    zip \
    gzip \
    mc \
    mariadb-client \
    procps \
    openssh-client \
    lsof \
    openssl \
    jq \
    build-essential \
    && locale-gen en_US.UTF-8

# The timezone is set after the packages, not before them.
#
# It used to open the first RUN, and a layer's cache key is its whole command —
# so the project's timezone was part of the key of the heaviest layer in the
# image, and of every layer built on it. Two projects on one machine with
# different timezones therefore shared nothing past the base image: two full
# copies of the PHP toolchain for the sake of one symlink. Set here, the layers
# above are the same for every timezone and docker keeps one copy of them.
#
# The end state is the same as before. tzdata arrives above as a dependency
# (php-fpm and python3 both pull it; checked in a production php container on
# 2026-10-07), configures itself to UTC in the noninteractive install, and these
# two lines are what it would have read had they come first. Where nothing pulls
# tzdata the link dangles, exactly as it did when it was written first.
RUN ln -snf /usr/share/zoneinfo/UTC /etc/localtime && echo UTC > /etc/timezone

# The Python the project asked for, not the one the distribution carries.
#
# Until 4.7.0 this was `apt-get install python3`, and python/version was asked
# by setup, written into the config and read by nothing: the image got 3.10 on
# Ubuntu 22.04 and 3.14 on 26.04, whatever the project said. uv installs a
# prebuilt CPython (python-build-standalone) of any release from 3.8 on, for
# amd64 and arm64 alike, in seconds and on any Ubuntu — a PPA would tie the
# offer to the releases somebody packaged for this exact distribution.
#
# uv is copied from its own image at a pinned tag: the same binary on every
# build, and nothing piped from the network into a shell.
#
# A project that names no version keeps the distribution's Python, as before:
# setup writes python/version for every custom Python project, so only one
# written by hand or before setup asked lands here.
RUN apt-get install -y \
    python3 \
    python3-pip \
    python3-venv \
    python3-dev


# The image is checked for the Node it was asked for, not for "a Node".
#
# NodeSource's setup script exits 0 when it fails: every step reads
# `if ! cmd; then handle_error "$?" ...`, and after the `!` $? is 0. Its apt
# update or its key download can fail, the script says "Error" and succeeds,
# and `apt-get install nodejs` then takes whatever the distribution carries —
# Node 12 on Ubuntu 22.04, with npm from apt beside it. The build stayed green
# and Docker cached that layer, so every later rebuild reused it.
#
# What made its apt update fail, measured 2026-11-24: the ondrej/php PPA changed
# its Label to "PPA for PHP (deprecated)". The index in a cached layer still has
# the old one, and a plain `apt update` refuses a repository whose Label moved.
# Every other apt line in these images passes --allow-releaseinfo-change; the
# script's does not, so the index is refreshed here first, where it can be.
RUN set -eux; \
    apt-get -y --allow-releaseinfo-change update; \
    curl -fsSL https://deb.nodesource.com/setup_18.x -o /tmp/nodesource_setup.sh; \
    bash /tmp/nodesource_setup.sh; \
    rm -f /tmp/nodesource_setup.sh; \
    test -s /usr/share/keyrings/nodesource.gpg \
        || { echo "madock: the NodeSource setup script did not configure its repository; see its Error line above"; exit 1; }; \
    apt-get -y --allow-releaseinfo-change update; \
    apt-get install -y nodejs; \
    command -v npm >/dev/null 2>&1 || apt-get install -y npm; \
    node -v | grep -q '^v18\.' \
        || { echo "madock: nodejs/version asks for Node 18, the image got $(node -v)"; exit 1; }; \
    npm -v
RUN mkdir -p /var/www/.npm && chown <UID>:<GID> /var/www/.npm
RUN npm install -g grunt-cli && npm cache clean --force

RUN apt-get install -y cron
RUN mkdir -p /var/www/.ssh/ && mkdir -p /var/www/scripts/ && mkdir -p /var/www/var/ && mkdir -p /var/www/var/log/
RUN usermod -u <UID> -o www-data && groupmod -g <GID> -o www-data \
    && chown -R <UID>:<GID> /var/www
RUN apt-get clean && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/* \
    && rm -f /var/log/faillog && rm -f /var/log/lastlog
WORKDIR /var/www/html

EXPOSE 8000 5000 3000

# madock's local CA, trusted inside the container as on the host, so code in
# it can call https://<project>.test. madock put the CA only into the host's
# store; on OrbStack it reached the container's bundle because OrbStack copies
# the host's roots in, but without a hash file OpenSSL — PHP's file_get_contents,
# curl in Python — did not find it, and on Docker Desktop it was not there at
# all. madockCA.crt is empty when this installation has no CA (nginx/ssl off).
COPY madockCA.crt /tmp/madockCA.crt
RUN if [ -s /tmp/madockCA.crt ] && command -v update-ca-certificates >/dev/null 2>&1; then \
        mkdir -p /usr/local/share/ca-certificates \
        && cp /tmp/madockCA.crt /usr/local/share/ca-certificates/madockCA.crt \
        && update-ca-certificates; \
    fi; rm -f /tmp/madockCA.crt



# madock: permissive umask (002) for cross-user file writes in dev — makes
# new files group-writable so root-created files don't block www-data and
# vice versa. Sourced by interactive shells, non-interactive bash -c
# (via BASH_ENV), and the container CMD wrapper. Toggle via
# permissions/umask/permissive=false in config for prod-like setups.
ENV BASH_ENV=/etc/madock-umask.sh
RUN printf 'umask 0002\n' > /etc/madock-umask.sh \
    && mkdir -p /etc/profile.d \
    && printf 'umask 0002\n' > /etc/profile.d/madock-umask.sh \
    && touch /etc/bash.bashrc \
    && printf '\numask 0002\n' >> /etc/bash.bashrc \
    && chmod 644 /etc/madock-umask.sh /etc/profile.d/madock-umask.sh

CMD ["sleep", "infinity"]