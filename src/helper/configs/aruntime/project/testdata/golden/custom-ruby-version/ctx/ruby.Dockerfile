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

# The Ruby the project asked for, not the one the distribution carries.
#
# Until 4.7.0 this was `apt-get install ruby-full`, and ruby/version was asked
# by setup, written into the config and read by nothing: the image got whatever
# Ruby the Ubuntu release shipped. ruby-build compiles the release asked for,
# on any Ubuntu and either architecture; the layer is cached, so the minutes it
# takes are paid once per version, not per rebuild.
#
# A version may be given as a series ("3.3") or exactly ("3.3.8"). A series
# takes its newest stable release that this ruby-build knows, which is why
# ruby-build is pinned: the same tag resolves "3.3" the same way on every build.
#
# A project that names no version keeps the distribution's Ruby, as before.
RUN set -eux; \
    apt-get install -y autoconf patch libssl-dev libyaml-dev libreadline-dev zlib1g-dev libgmp-dev libffi-dev libncurses-dev; \
    git clone --depth 1 --branch v20261204.1 https://github.com/rbenv/ruby-build.git /tmp/ruby-build; \
    PREFIX=/usr/local /tmp/ruby-build/install.sh; \
    rm -rf /tmp/ruby-build; \
    want="3.3"; \
    if ruby-build --definitions | grep -qx "$want"; then \
        full="$want"; \
    else \
        full="$(ruby-build --definitions | grep -E "^$(printf '%s' "$want" | sed 's/\./\\./g')\.[0-9]+$" | sort -V | tail -1)"; \
    fi; \
    [ -n "$full" ] || { echo "madock: ruby/version asks for $want, which this ruby-build does not know"; exit 1; }; \
    MAKE_OPTS="-j$(nproc)" ruby-build "$full" /usr/local; \
    rm -rf /tmp/ruby-build.*; \
    got="$(ruby -e 'print RUBY_VERSION')"; \
    [ "$got" = "$full" ] || { echo "madock: ruby/version asks for $want ($full), the image got $got"; exit 1; }

RUN gem install bundler



RUN apt-get install -y cron
RUN mkdir -p /var/www/.ssh/ && mkdir -p /var/www/scripts/ && mkdir -p /var/www/var/ && mkdir -p /var/www/var/log/
RUN usermod -u <UID> -o www-data && groupmod -g <GID> -o www-data \
    && chown -R <UID>:<GID> /var/www
RUN apt-get clean && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/* \
    && rm -f /var/log/faillog && rm -f /var/log/lastlog
WORKDIR /var/www/html

EXPOSE 3000 4567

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