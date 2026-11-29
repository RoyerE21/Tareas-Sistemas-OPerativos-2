# Preguntas de Análisis - Laboratorio 2

### 1. ¿Por qué es relevante que `www-data` tenga UID 1003 dentro de ambos contenedores?
Porque el sistema anfitrión tiene los archivos de WordPress en `/home/orh` con el usuario `orh` (cuyo UID es `1003`) y con permisos cerrados (`750` y `640`). Al hacer que `www-data` dentro de `web1` y `web2` también use el UID `1003`, ambos contenedores pueden leer y escribir archivos (como `wp-config.php`, plugins o imágenes subidas) sin errores de permisos y sin tener que abrir permisos inseguros como `777` en el servidor.

### 2. ¿Qué ventaja ofrece ajustar el UID/GID en el `entrypoint` en lugar de incorporarlo como `ARG` de construcción?
La principal ventaja es que la imagen de Docker queda reutilizable. Si el UID/GID se define cuando arranca el contenedor (`entrypoint` usando el archivo `.env`), podemos cambiar el usuario o usar la misma imagen en otro proyecto con un UID diferente sin tener que volver a compilar todo el `Dockerfile` desde cero.

### 3. ¿Qué ocurriría si `web1` utilizara UID 33 y `web2` UID 1003?
`web2` funcionaría bien porque coincide con el dueño de `/home/orh` (`1003`), pero `web1` (con UID `33`) tendría errores de "Permiso denegado" al intentar escribir en la carpeta (por ejemplo, al instalar plugins, subir imágenes o crear archivos). Además, si `web1` lograra crear algún archivo con UID `33`, `web2` después no podría modificarlo ni borrarlo.

### 4. ¿Por qué Redis Object Cache no es, por sí solo, el responsable de mantener el inicio de sesión nativo de WordPress?
Porque WordPress no usa sesiones tradicionales de PHP (`$_SESSION`) para mantener al usuario conectado; en su lugar, usa cookies guardadas en el navegador del usuario y verifica los tokens de sesión directamente contra la base de datos (en la tabla `wp_usermeta`). Redis Object Cache solo acelera esas consultas guardando copias en memoria, pero el estado real de la sesión sigue viviendo entre la cookie del navegador y MariaDB.

### 5. ¿Qué datos deben ser idénticos o compartidos para que cualquier réplica valide la cookie de autenticación?
Para que tanto `web1` como `web2` acepten la misma cookie de sesión sin pedir contraseña de nuevo, ambas réplicas deben compartir:
* Las mismas llaves y sales criptográficas (`AUTH_KEY`, `SECURE_AUTH_KEY`, `LOGGED_IN_KEY`, `NONCE_KEY`, etc.) definidas en el mismo archivo `wp-config.php`.
* La misma base de datos (`mariadb`), donde se guardan los usuarios y sus tokens de sesión activos.
* La misma URL pública (`WP_HOME` y `WP_SITEURL` apuntando a `http://localhost:803`).

### 6. ¿Qué diferencia existe entre balanceo de carga y alta disponibilidad?
* **Balanceo de carga:** Es repartir las visitas o peticiones entre varios servidores (por ejemplo, alternando entre `web1` y `web2`) para que ninguno se sature y el sitio responda más rápido.
* **Alta disponibilidad:** Es lograr que el sistema siga funcionando sin caerse si uno de sus componentes falla (por ejemplo, que HAProxy detecte que `web1` se apagó y mande todo el tráfico a `web2` automáticamente).

### 7. ¿Por qué esta solución no es completamente tolerante a fallos?
Porque solo se duplicó la capa web (`web1` y `web2`), pero el resto de la arquitectura sigue teniendo puntos únicos de fallo (*Single Points of Failure*). Si se cae HAProxy, se cae MariaDB, se cae Redis o se apaga la máquina virtual anfitriona, toda la página deja de funcionar.

### 8. ¿Qué ocurre si falla MariaDB?
Todo el sitio web de WordPress deja de funcionar inmediatamente y muestra un error de conexión con la base de datos. Aunque `web1`, `web2` y HAProxy sigan encendidos, no pueden cargar entradas, usuarios ni configuraciones porque solo hay una instancia de MariaDB.

### 9. ¿Qué ocurre si falla Redis? Distinga entre caché de objetos y sesiones PHP de plugins.
* **Con la caché de objetos de WordPress:** El sitio no se cae; WordPress simplemente deja de usar la caché rápida en memoria y vuelve a consultar directamente a MariaDB (la página seguirá cargando, aunque un poco más lento, y el plugin mostrará estado desconectado).
* **Con las sesiones PHP de plugins (`session.save_handler = redis`):** Si algún plugin o código externo usaba sesiones nativas de PHP (`$_SESSION`), esas sesiones sí fallarán o se perderán mientras Redis esté caído porque PHP está configurado para guardarlas exclusivamente ahí.

### 10. ¿Qué limitación presenta `/home/orh` si las réplicas se trasladan a hosts distintos?
`/home/orh` es una carpeta local en el disco de una sola máquina virtual (*bind mount* local). Si `web1` estuviera en un servidor físico o virtual y `web2` en otro distinto, cada uno tendría su propia carpeta local separada y los archivos (como imágenes subidas o plugins nuevos) no se sincronizarían entre ellos. Para resolverlo habría que usar almacenamiento compartido en red (como NFS o un almacenamiento de objetos tipo S3).

### 11. ¿Qué función cumplen `fall 1` y `rise 2` en HAProxy?
Controlan qué tan rápido HAProxy marca un servidor web como caído o recuperado según sus chequeos de salud:
* **`fall 1`:** Indica que con **1 solo chequeo de salud fallido**, HAProxy marca inmediatamente ese servidor como `DOWN` (caído) y deja de enviarle usuarios.
* **`rise 2`:** Indica que cuando el servidor vuelve a encenderse, debe pasar **2 chequeos de salud seguidos sin errores** para que HAProxy lo vuelva a marcar como `UP` y le envíe tráfico otra vez.

### 12. ¿Por qué no se expone MariaDB ni Redis mediante `ports`?
Por seguridad. Si no se declaran `ports` en `compose.yaml`, MariaDB y Redis quedan aislados dentro de la red interna privada de Docker (`webnet`), donde solo `web1` y `web2` pueden hablar con ellos. Así evitamos que cualquier persona o programa desde fuera del host intente conectarse o atacar la base de datos o la caché directamente.

### 13. ¿Qué riesgo representa que un usuario pertenezca al grupo `docker`?
Pertenecer al grupo `docker` equivale prácticamente a tener permisos de administrador (`root`) en todo el sistema operativo anfitrión. Cualquier usuario en ese grupo puede levantar un contenedor montando la raíz del disco (`/`) del servidor y leer o modificar archivos críticos del sistema (como `/etc/shadow` o `/etc/sudoers`), saltándose la seguridad de Linux.

### 14. ¿Por qué una solicitud que estaba en ejecución podría fallar aunque exista otra réplica?
Porque el chequeo de salud de HAProxy ocurre cada segundo (`inter 1s`). Si un usuario justo envió una petición a `web1` en el instante en que `web1` se cayó o se detuvo abruptamente, esa conexión específica ya estaba abierta contra `web1` y se cortará o dará error antes de que HAProxy lo marque como `DOWN` y redirija las siguientes peticiones hacia `web2`.

### 15. ¿Qué componentes deberían duplicarse para eliminar los puntos únicos de fallo?
Para eliminar los puntos únicos de fallo habría que duplicar:
1. **El balanceador de carga:** Tener al menos dos nodos de HAProxy con una IP flotante (por ejemplo usando Keepalived).
2. **La base de datos:** Implementar un clúster de MariaDB (por ejemplo con MariaDB Galera Cluster o replicación primario-réplica con *failover* automático).
3. **La caché/sesiones:** Configurar Redis en alta disponibilidad (usando Redis Sentinel o Redis Cluster).
4. **El almacenamiento de archivos y el host:** Usar almacenamiento compartido redundante y distribuir los contenedores en varios servidores físicos o máquinas virtuales distintas.

### 16. ¿Cómo cambiaría este laboratorio al implementarlo en Docker Swarm o Kubernetes?
* **Orquestación en varios nodos:** En lugar de correr todos los contenedores en una sola máquina virtual con `docker compose`, Swarm o Kubernetes repartirían las réplicas (`web1`, `web2`, etc.) automáticamente entre varios servidores (nodos) distintos.
* **Autorreparación (*Self-healing*):** Si un contenedor o nodo se cae, Kubernetes o Swarm crearían automáticamente una réplica nueva para mantener el número deseado de instancias sin intervención manual.
* **Almacenamiento y secretos:** Ya no se usaría un directorio local como `/home/orh` ni un archivo `.env` plano; en su lugar se usarían volúmenes persistentes en red (`PersistentVolumes` en Kubernetes) y gestores nativos de secretos (`Secrets` y `ConfigMaps`).
* **Balanceo integrado:** Ambos sistemas incluyen su propio descubrimiento de servicios y balanceo interno (como `Services` e `Ingress` en Kubernetes), lo que simplifica o reemplaza parte de la configuración manual de HAProxy.
