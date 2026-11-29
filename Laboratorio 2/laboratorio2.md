# Historial de comandos - Laboratorio 2

```bash
    1  ls
    2  mv Descargas/grafana.zip .
    3  ls
    4  unzip grafana.zip 
    5  ls
    6  lsmod | grep vbox
    7  systemctl status vboxservice
    8  sudo reebot
    9  123
   10  sudo reboot
   11  sudo systemctl status virtualbox-guest-utils
   12  dpkg -l | grep virtualbox
   13  sudo apt update
   14  sudo apt install virrtualbox-guest-utils virtualbox-guest-x11 virtualbox-guest-dkms
   15  sudo apt install virtualbox-guest-utils virtualbox-guest-x11 virtualbox-guest-dkms
   16  lsb_release -a
   17  sudo apt install virtualbox-guest-utils virtualbox-guest-x11
   18  sudo reeboot
   19  sudo reboot
   20  sudo apt install virtualbox-guest-utils virtualbox-guest-x11
   21  ps aux | grep VboxClient
   22  VboxClient --clipboard &
   23  ps aux | grep VBoxClient
   24  VboxClient --clipboard &
   25  VBoxClient --clipboard &
   26  VBoxClient --draganddrop
   27  # Add Docker's official GPG key:
   28  sudo apt update
   29  sudo apt install ca-certificates curl
   30  sudo install -m 0755 -d /etc/apt/keyrings
   31  sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
   32  sudo chmod a+r /etc/apt/keyrings/docker.asc
   33  # Add the repository to Apt sources:
   34  sudo tee /etc/apt/sources.list.d/docker.sources <<EOF
   35  Types: deb
   36  URIs: https://download.docker.com/linux/ubuntu
   37  Suites: $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}")
   38  Components: stable
   39  Architectures: $(dpkg --print-architecture)
   40  Signed-By: /etc/apt/keyrings/docker.asc
   41  EOF
   42  sudo apt update
   43  sudo apt install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
   44  sudo systemctl status docker
   45  sudo systemctl start docker
   46  sudo docker run hello-world
   47  docker --version
   48  docker compose version
   49  docker ps -a
   50  sudo groupadd docker
   51  sudo usermod -aG docker prueba
   52  getent group docker
   53  sudo reboot
   54  id
   55  groups
   56  ls
   57  ls grafana/
   58  ls grafana/proyecto/
   59  cd grafana/proyecto/
   60  ls
   61  docker compose up -d
   62  docker ps
   63  ip a
   64  inet 10.0.2.15/24
   65  cat init-db.sql
   66  docker --version
   67  docker compose version
   68  docker info
   69  mkdir -p ~/wordpress-lab/web
   70  mkdir -p ~/wordpress-lab/haproxy
   71  cd ~/wordpress-lab
   72  nano .env
   73  id
   74  mkdir -p ~/wordpress-data
   75  cd ~/wordpress-data
   76  curl -fsSL https://wordpress.org/latest.tar.gz | tar -xz --strip-components=1
   77  ls wp-login.php
   78  ls -ld ~/wordpress-data
   79  getent passwd orh
   80  id orh
   81  id
   82  sudo groupadd -g 1003 orh
   83  sudo useradd -m -u 1003 -g 1003 -s /bin/bash orh
   84  sudo chown -R orh:orh /home/orh
   85  sudo chmod 750 /home/orh
   86  sudo groupadd -g 1003 orh
   87  sudo useradd -m -u 1003 -g 1003 -s /bin/bash orh
   88  sudo chown -R orh:orh /home/orh
   89  sudo chmod 750 /home/orh
   90  id orh
   91  sudo stat -c '%U:%G %u:%g %a %n' /home/orh
   92  sudo -u orh ls -la /home/orh
   93  sudo -u orh bash -c 'curl -fsSL https://wordpress.org | tar -xz --strip-components=1 -C /home/orh'
   94  sudo chown -R orh:orh /home/orh
   95  sudo find /home/orh -type d -exec chmod 750 {} \;
   96  sudo find /home/orh -type f -exec chmod 640 {} \;
   97  sudo -u orh bash -c 'curl -fsSL https://wordpress.org | tar -xz --strip-components=1 -C /home/orh'
   98  sudo chown -R orh:orh /home/orh
   99  sudo find /home/orh -type d -exec chmod 750 {} \;
  100  sudo find /home/orh -type f -exec chmod 640 {} \;
  101  cd /tmp
  102  sudo -u orh wget -O wordpress.tar.gz https://wordpress.org
  103  sudo -u orh tar -xzf /tmp/wordpress.tar.gz --strip-components=1 -C /home/orh
  104  rm -f /tmp/wordpress.tar.gz
  105  sudo rm -f /tmp/wordpress.tar.gz
  106  U1="https://wordpress.org"
  107  U2="latest.tar.gz"
  108  sudo -u orh wget -O /tmp/wp.tgz "$U1/$U2"
  109  sudo -u orh tar -xzf /tmp/wp.tgz --strip-components=1 -C /home/orh
  110  sudo rm -f /tmp/wp.tgz
  111  sudo chown -R orh:orh /home/orh
  112  sudo find /home/orh -type d -exec chmod 750 {} \;
  113  sudo find /home/orh -type f -exec chmod 640 {} \;
  114  sudo stat -c '%U:%G %u:%g %a %n' /home/orh/wp-login.php
  115  cd ~/wordpress-lab
  116  ls -la .env compose.yaml haproxy/haproxy.cfg web/Dockerfile web/docker-entrypoint.sh web/redis-session.ini
  117  cd ~/wordpress-lab
  118  chmod 600 .env
  119  cat <<'EOF' > web/Dockerfile
FROM php:8.3-apache-bookworm

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        curl \
        libfreetype6-dev \
        libicu-dev \
        libjpeg62-turbo-dev \
        libpng-dev \
        libzip-dev \
        passwd \
        unzip \
    && docker-php-ext-configure gd \
        --with-freetype \
        --with-jpeg \
    && docker-php-ext-install -j"$(nproc)" \
        gd \
        intl \
        mysqli \
        opcache \
        pdo \
        pdo_mysql \
        zip \
    && pecl install redis \
    && docker-php-ext-enable redis \
    && a2enmod rewrite headers \
    && sed -ri \
        's/AllowOverride None/AllowOverride All/g' \
        /etc/apache2/apache2.conf \
    && echo "ServerName localhost" \
        > /etc/apache2/conf-available/servername.conf \
    && a2enconf servername \
    && rm -rf /var/lib/apt/lists/*

RUN printf '\n# Permisos predeterminados de la aplicación\numask 0027\n' \
    >> /etc/apache2/envvars

COPY redis-session.ini \
    /usr/local/etc/php/conf.d/zz-redis-session.ini

COPY docker-entrypoint.sh \
    /usr/local/bin/wordpress-entrypoint

RUN chmod 0755 /usr/local/bin/wordpress-entrypoint

ENTRYPOINT ["wordpress-entrypoint"]
CMD ["apache2-foreground"]
EOF

  120  cat <<'EOF' > web/redis-session.ini
session.save_handler = redis
session.save_path = "tcp://redis:6379?database=1&prefix=PHPREDIS_SESSION:"

session.use_strict_mode = 1
session.cookie_httponly = 1
session.cookie_samesite = "Lax"
EOF

  121  cat <<'EOF' > web/docker-entrypoint.sh
#!/usr/bin/env bash
set -Eeuo pipefail

APP_UID="${APP_UID:-33}"
APP_GID="${APP_GID:-33}"

error() {
    printf 'ERROR: %s\n' "$*" >&2
    exit 1
}

case "${APP_UID}" in
    ''|*[!0-9]*)
        error "APP_UID debe ser un entero positivo."
        ;;
esac

case "${APP_GID}" in
    ''|*[!0-9]*)
        error "APP_GID debe ser un entero positivo."
        ;;
esac

if [ "$(id -u)" -ne 0 ]; then
    error "El contenedor debe iniciar como root para ajustar www-data."
fi

if ! id www-data >/dev/null 2>&1; then
    error "No existe el usuario interno www-data."
fi

current_uid="$(id -u www-data)"
current_gid="$(id -g www-data)"

uid_owner="$(getent passwd "${APP_UID}" | cut -d: -f1 || true)"
gid_owner="$(getent group "${APP_GID}" | cut -d: -f1 || true)"

if [ -n "${uid_owner}" ] && [ "${uid_owner}" != "www-data" ]; then
    error "El UID ${APP_UID} ya pertenece a ${uid_owner} dentro del contenedor."
fi

if [ -n "${gid_owner}" ] && [ "${gid_owner}" != "www-data" ]; then
    error "El GID ${APP_GID} ya pertenece al grupo ${gid_owner} dentro del contenedor."
fi

if [ "${current_gid}" != "${APP_GID}" ]; then
    groupmod --gid "${APP_GID}" www-data
fi

if [ "${current_uid}" != "${APP_UID}" ] || [ "${current_gid}" != "${APP_GID}" ]; then
    usermod --uid "${APP_UID}" --gid "${APP_GID}" www-data
fi

install -d -o www-data -g www-data -m 0755 /var/run/apache2 /var/lock/apache2

printf 'Iniciando Apache: www-data usa UID=%s GID=%s\n' "$(id -u www-data)" "$(id -g www-data)"

exec docker-php-entrypoint "$@"
EOF

  122  chmod 0755 web/docker-entrypoint.sh
  123  cat <<'EOF' > haproxy/haproxy.cfg
global
    log stdout format raw local0
    maxconn 2000

defaults
    log global
    mode http

    option httplog
    option dontlognull
    option forwardfor
    option http-server-close
    option redispatch

    retries 2

    timeout connect 5s
    timeout client  50s
    timeout server  50s

frontend wordpress_front
    bind :80

    http-request set-header X-Forwarded-Proto http
    http-request set-header X-Forwarded-Port 803

    default_backend wordpress_pool

backend wordpress_pool
    balance roundrobin

    option httpchk
    http-check send meth GET uri /wp-login.php ver HTTP/1.1 hdr Host localhost
    http-check expect status 200

    http-response set-header X-Backend %[srv_name]

    server web1 web1:80 check inter 1s fall 1 rise 2
    server web2 web2:80 check inter 1s fall 1 rise 2

listen stats
    bind :8404
    mode http

    stats enable
    stats uri /stats
    stats refresh 2s
EOF

  124  cat <<'EOF' > compose.yaml
name: wordpress-ha-lab

x-wordpress-identity: &wordpress_identity
  APP_UID: "${WORDPRESS_UID:?Defina WORDPRESS_UID en el archivo .env}"
  APP_GID: "${WORDPRESS_GID:?Defina WORDPRESS_GID en el archivo .env}"

services:
  mariadb:
    image: mariadb:11.4
    restart: unless-stopped
    environment:
      MARIADB_ROOT_PASSWORD: rootpassword
      MARIADB_DATABASE: mi_base_de_datos
      MARIADB_USER: usuario
      MARIADB_PASSWORD: password
    volumes:
      - mariadb_data:/var/lib/mysql
    networks:
      - webnet
    healthcheck:
      test: ["CMD", "healthcheck.sh", "--connect", "--innodb_initialized"]
      interval: 5s
      timeout: 5s
      retries: 20
      start_period: 20s

  redis:
    image: redis:7.4-alpine
    restart: unless-stopped
    command: ["redis-server", "--appendonly", "yes", "--save", "60", "1"]
    volumes:
      - redis_data:/data
    networks:
      - webnet
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10
      start_period: 5s

  web1: &wordpress_web
    image: wordpress-ha-php:8.3
    build:
      context: ./web
      dockerfile: Dockerfile
    restart: unless-stopped
    volumes:
      - /home/orh:/var/www/html
    depends_on:
      mariadb:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - webnet
    healthcheck:
      test: ["CMD-SHELL", "curl -fsS http://127.0.0 >/dev/null || exit 1"]
      interval: 5s
      timeout: 3s
      retries: 20
      start_period: 30s
    environment:
      <<: *wordpress_identity
      BACKEND_NAME: web1
    hostname: web1

  web2:
    <<: *wordpress_web
    environment:
      <<: *wordpress_identity
      BACKEND_NAME: web2
    hostname: web2

  haproxy:
    image: haproxy:3.2-alpine
    restart: unless-stopped
    ports:
      - "803:80"
      - "8404:8404"
    volumes:
      - ./haproxy/haproxy.cfg:/usr/local/etc/haproxy/haproxy.cfg:ro
    depends_on:
      - web1
      - web2
    networks:
      - webnet

networks:
  webnet:
    driver: bridge

volumes:
  mariadb_data:
  redis_data:
EOF

  125  cat <<'EOF' > haproxy/haproxy.cfg
global
    log stdout format raw local0
    maxconn 2000

defaults
    log global
    mode http

    option httplog
    option dontlognull
    option forwardfor
    option http-server-close
    option redispatch

    retries 2

    timeout connect 5s
    timeout client  50s
    timeout server  50s

frontend wordpress_front
    bind :80

    http-request set-header X-Forwarded-Proto http
    http-request set-header X-Forwarded-Port 803

    default_backend wordpress_pool

backend wordpress_pool
    balance roundrobin

    option httpchk
    http-check send meth GET uri /wp-login.php ver HTTP/1.1 hdr Host localhost
    http-check expect status 200

    http-response set-header X-Backend %[srv_name]

    server web1 web1:80 check inter 1s fall 1 rise 2
    server web2 web2:80 check inter 1s fall 1 rise 2

listen stats
    bind :8404
    mode http

    stats enable
    stats uri /stats
    stats refresh 2s
EOF

  126  cat <<'EOF' > compose.yaml
name: wordpress-ha-lab

x-wordpress-identity: &wordpress_identity
  APP_UID: "${WORDPRESS_UID:?Defina WORDPRESS_UID en el archivo .env}"
  APP_GID: "${WORDPRESS_GID:?Defina WORDPRESS_GID en el archivo .env}"

services:
  mariadb:
    image: mariadb:11.4
    restart: unless-stopped
    environment:
      MARIADB_ROOT_PASSWORD: rootpassword
      MARIADB_DATABASE: mi_base_de_datos
      MARIADB_USER: usuario
      MARIADB_PASSWORD: password
    volumes:
      - mariadb_data:/var/lib/mysql
    networks:
      - webnet
    healthcheck:
      test: ["CMD", "healthcheck.sh", "--connect", "--innodb_initialized"]
      interval: 5s
      timeout: 5s
      retries: 20
      start_period: 20s

  redis:
    image: redis:7.4-alpine
    restart: unless-stopped
    command: ["redis-server", "--appendonly", "yes", "--save", "60", "1"]
    volumes:
      - redis_data:/data
    networks:
      - webnet
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
   



  127  ls -la .env compose.yaml haproxy/haproxy.cfg web/Dockerfile web/docker-entrypoint.sh web/redis-session.ini
  128  docker compose build --no-cache web1 web2
  129  docker compose up -d
  130  docker compose ps
  131  docker compose logs web1 | grep -E 'Iniciando Apache|ERROR'
  132  docker compose exec web1 id www-data
  133  docker compose exec web2 id www-data
  134  cd ~/wordpress-lab
  135  cat <<'EOF' > .env
WORDPRESS_UID=1003
WORDPRESS_GID=1003
EOF

  136  chmod 600 .env
  137  docker compose up -d --force-recreate --no-deps web1 web2
  138  docker compose exec web1 id www-data
  139  docker compose exec web2 id www-data
  140  docker compose exec web1 touch /var/www/html/prueba.txt
  141  ls -ln /home/orh/prueba.txt
  142  ls -l /home/orh/prueba.txt
  143  sudo -u orh rm /home/orh/prueba.txt
  144  sudo -u orh ls -la /home/orh
  145  cd ~/wordpress-lab
  146  sed -i 's/http-check expect status 200/http-check expect rstatus ^(200|302)$/' haproxy/haproxy.cfg
  147  docker compose restart haproxy
  148  cd ~/wordpress-lab
  149  sudo chown orh:orh /home/orh/wp-config.php
  150  sudo chmod 600 /home/orh/wp-config.php
  151  sed -i 's/http-check expect rstatus \^(200|302)\$/http-check expect status 200/' haproxy/haproxy.cfg
  152  docker compose restart haproxy
  153  sleep 10
  154  docker compose ps
  155  sudo -u orh python3 - <<'PY'
path = "/home/orh/wp-config.php"
with open(path, "r") as f:
    content = f.read()

marker = "/* That's all, stop editing! Happy publishing. */"
block = """/*
 * URL pública servida por HAProxy.
 */
define( 'WP_HOME', 'http://localhost:803' );
define( 'WP_SITEURL', 'http://localhost:803' );

/*
 * Redis Object Cache.
 */
define( 'WP_REDIS_CLIENT', 'phpredis' );
define( 'WP_REDIS_HOST', 'redis' );
define( 'WP_REDIS_PORT', 6379 );
define( 'WP_REDIS_DATABASE', 0 );
define( 'WP_REDIS_PREFIX', 'wordpress-ha:' );

define( 'WP_REDIS_TIMEOUT', 1 );
define( 'WP_REDIS_READ_TIMEOUT', 1 );

/*
 * Permite modificaciones directas realizadas por WordPress.
 * Los archivos continuarán perteneciendo al UID 1003.
 */
define( 'FS_METHOD', 'direct' );

"""

if "WP_REDIS_HOST" not in content:
    content = content.replace(marker, block + marker, 1)
    with open(path, "w") as f:
        f.write(content)
    print("wp-config.php actualizado correctamente.")
else:
    print("La configuración de Redis ya estaba presente.")
PY

  156  sudo chown orh:orh /home/orh/wp-config.php
  157  sudo chmod 600 /home/orh/wp-config.php
  158  sudo install -d -o orh -g orh -m 0750 /home/orh/wp-content/mu-plugins
  159  sudo tee /home/orh/wp-content/mu-plugins/backend-indicator.php >/dev/null <<'PHP'
<?php
/**
 * Plugin Name: Indicador del backend
 * Description: Muestra qué réplica web atendió la solicitud.
 */

function laboratorio_backend_name(): string {
    $backend = getenv('BACKEND_NAME');

    if ($backend !== false && $backend !== '') {
        return $backend;
    }

    return gethostname() ?: 'desconocido';
}

add_action(
    'admin_bar_menu',
    static function (WP_Admin_Bar $admin_bar): void {
        $admin_bar->add_node(
            [
                'id'    => 'laboratorio-backend',
                'title' => 'Backend: ' . esc_html(laboratorio_backend_name()),
                'href'  => false,
            ]
        );
    },
    100
);

add_action(
    'send_headers',
    static function (): void {
        header('X-WordPress-Backend: ' . laboratorio_backend_name());
    }
);
PHP

  160  sudo chown orh:orh /home/orh/wp-content/mu-plugins/backend-indicator.php
  161  sudo chmod 640 /home/orh/wp-content/mu-plugins/backend-indicator.php
  162  for i in $(seq 1 10); do     printf "Solicitud %02d: " "$i";     curl -sI -H 'Connection: close' "http://localhost:803/?probe=$i"     | awk -F': ' 'tolower($1) == "x-backend" { gsub("\r", "", $2); print $2 }'; done
  163  prueba@prueba-VirtualBox:~/wordpress-lab$ for i in $(seq 1 10); do
  164  done
  165  Solicitud 01: web2
  166  Solicitud 02: web1
  167  Solicitud 03: web2
  168  Solicitud 04: web1
  169  Solicitud 05: web2
  170  Solicitud 06: web1
  171  Solicitud 07: web2
  172  Solicitud 08: web1
  173  Solicitud 09: web2
  174  Solicitud 10: web1
  175  prueba@prueba-VirtualBox:~/wordpress-lab$ 
  176  cd ~/wordpress-lab
  177  docker compose stop web1
  178  sleep 2
  179  curl -sI http://localhost:803/ | grep -i x-backend
  180  docker compose start web1
  181  sleep 5
  182  docker compose stop web2
  183  curl -sI http://localhost:803/ | grep -i x-backend
  184  docker compose start web2
  185  sudo find /home/orh \( ! -uid 1003 -o ! -gid 1003 \) -printf '%u:%g %m %p\n'
  186  history
  187  cd ~/wordpress-lab
  188  docker compose start web2
  189  docker compose ps
  190  history
  191  cd ~/wordpress-lab
  192  {   echo "# Historial de comandos - Laboratorio 2";   echo "";   echo '```bash';   history;   echo '```'; } > laboratorio2.md
  193  cd ~/wordpress-lab
  194  docker compose start web1 web2
  195  sleep 10
  196  docker compose ps
  197  docker compose exec web1 id www-data
  198  docker compose exec web2 id www-data
  199  sudo -u orh ls -la /home/orh
  200  for i in $(seq 1 10); do     printf "Solicitud %02d: " "$i";     curl -sI -H 'Connection: close' "http://localhost:803/?probe=$i"     | awk -F': ' 'tolower($1) == "x-backend" { gsub("\r", "", $2); print $2 }'; done
  201  docker compose stop web1
  202  docker compose start web1
  203  sleep 8
  204  docker compose stop web2
  205  docker compose start web2
  206  docker compose ps
  207  cd ~/wordpress-lab
  208  {   echo "# Historial de comandos - Laboratorio 2";   echo "";   echo '```bash';   history;   echo '```'; } > laboratorio2.md
```
