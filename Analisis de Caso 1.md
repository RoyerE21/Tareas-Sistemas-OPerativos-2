Propuesta de implementación de una plataforma web institucional para la Universidad Latina


Diseño de la solución propuesta

Para implementar esta plataforma, se propone utilizar una infraestructura en la nube con una arquitectura de red híbrida, es decir, una combinación de red pública y red privada. Esta decisión se toma porque los sitios web de la universidad deben estar disponibles para cualquier persona desde Internet, pero los servidores, las bases de datos y la información interna deben mantenerse protegidos.
En la parte pública se encontrará el acceso a los sitios web y el balanceador de carga HAProxy, que será el encargado de recibir las solicitudes de los usuarios y distribuirlas entre los servidores disponibles. En la parte privada estarán los servidores que ejecutarán las aplicaciones mediante contenedores Docker, así como las bases de datos y los servicios de almacenamiento.
De esta manera, cuando un estudiante, docente o visitante ingrese a una página de la universidad, la solicitud pasará primero por los mecanismos de seguridad y posteriormente llegará al balanceador HAProxy. Este se encargará de dirigirla hacia el servidor que corresponda, donde se ejecutará la aplicación solicitada.
Se propone utilizar Docker para alojar los diferentes sitios web de los departamentos. Cada aplicación funcionará dentro de su propio contenedor, lo que permitirá mantener separados los servicios y evitar que un problema en una aplicación afecte directamente a las demás.
Por ejemplo, el departamento de Admisiones podría contar con un sitio desarrollado en WordPress, mientras que Biblioteca podría utilizar otra instalación de WordPress y algún departamento que requiera funcionalidades más específicas podría utilizar una aplicación desarrollada en Python o NodeJS.
De esta manera, la universidad tendría una plataforma centralizada, pero cada departamento podría administrar su propio contenido y disponer de las herramientas que necesite.

Justificación de las tecnologías seleccionadas

Para desarrollar la solución se propone utilizar Docker, HAProxy, WordPress y herramientas de automatización CI/CD, ya que permiten construir una infraestructura flexible y facilitan la administración de los diferentes servicios web.
En primer lugar, se utilizará Docker para ejecutar las aplicaciones dentro de contenedores independientes. La ventaja de esta tecnología es que permite instalar y ejecutar diferentes aplicaciones sin necesidad de configurar un servidor físico para cada una. Además, facilita la creación de nuevas instancias cuando sea necesario aumentar la capacidad de la plataforma.
Como herramienta principal para administrar los contenidos se propone WordPress, utilizando PHP como tecnología de ejecución. Esta elección se debe a que WordPress permite crear y administrar páginas web sin que los encargados de cada departamento necesiten conocimientos avanzados de programación. Por medio de su panel de administración podrán publicar noticias, imágenes, eventos, información académica y comunicados institucionales.
También se contempla utilizar Python y NodeJS para aquellos departamentos que requieran funcionalidades diferentes o aplicaciones más específicas.
Por otra parte, se utilizará HAProxy como balanceador de carga. Su función será recibir las solicitudes de los usuarios y distribuirlas entre las diferentes instancias de los servidores web. Esto permitirá evitar que todas las solicitudes lleguen a un único servidor y ayudará a mantener el funcionamiento de la plataforma cuando alguno de los servicios presente problemas.
Finalmente, se propone utilizar GitHub Actions como herramienta de automatización CI/CD. Esto permitirá gestionar los cambios realizados en las aplicaciones, ejecutar pruebas y automatizar la construcción y el despliegue de nuevas versiones de los contenedores. De esta manera, las actualizaciones se podrán realizar de forma más ordenada y se reducirán los errores que pueden producirse durante los procesos manuales.

Tipo de red: pública y privada

Para esta propuesta considero que la mejor alternativa es utilizar una arquitectura híbrida, combinando una red pública con una red privada.
La razón principal es que las páginas web de la universidad deben ser accesibles desde cualquier lugar, por lo que necesitan estar disponibles mediante Internet. Sin embargo, no todos los componentes de la infraestructura deben estar expuestos públicamente.
La red pública permitirá recibir las solicitudes de los usuarios y acceder a los sitios institucionales. En esta parte se encontrará el punto de entrada de la plataforma, junto con el balanceador HAProxy y los mecanismos de protección perimetral.
Por otro lado, la red privada se utilizará para alojar los servidores Docker, las bases de datos y los servicios internos. Estos componentes no tendrán acceso directo desde Internet, sino que recibirán únicamente las solicitudes autorizadas provenientes de los servicios correspondientes.
También se propone que los administradores de sistemas puedan ingresar a los servidores mediante una conexión VPN segura, evitando que los accesos administrativos estén expuestos públicamente.
Considero que esta distribución es conveniente porque permite mantener los sitios disponibles para los usuarios externos, pero al mismo tiempo protege la información y los recursos internos de la universidad.

Selección del balanceador: HAProxy

Se propone implementar HAProxy como balanceador de carga, debido a que permite distribuir las solicitudes entre diferentes servidores y comprobar si las instancias se encuentran funcionando correctamente.
Para esta solución se plantea utilizar dos instancias de HAProxy, una principal y otra de respaldo. De esta forma, si el balanceador principal presenta una falla, el secundario podrá asumir sus funciones mediante un mecanismo de conmutación por error.
Por ejemplo, si un estudiante ingresa al sitio web de Admisiones, HAProxy recibirá la solicitud y la enviará a una de las instancias disponibles de WordPress. Si uno de los servidores deja de responder, el balanceador podrá detectar esta situación y dejar de enviarle solicitudes, utilizando otra instancia que continúe funcionando.
Considero que esta herramienta es adecuada porque permite distribuir el tráfico, mejorar el aprovechamiento de los recursos y reducir las interrupciones de los servicios.
En cuanto a su implementación, se recomienda instalar HAProxy en máquinas virtuales dentro de la infraestructura en la nube, en lugar de comprar inicialmente un equipo físico especializado. Esto permitiría reducir la inversión inicial y facilitar la ampliación de los recursos conforme aumenten las necesidades de la universidad.

Análisis de escalabilidad

La escalabilidad es importante porque la cantidad de usuarios y los servicios que ofrece la universidad pueden aumentar con el tiempo. Por esta razón, la plataforma debe tener la capacidad de crecer sin necesidad de realizar cambios completos en su infraestructura.
Para conseguirlo, se propone utilizar escalabilidad horizontal mediante Docker. Esto significa que, cuando una aplicación reciba una cantidad elevada de solicitudes, se podrán crear nuevas instancias del mismo servicio para distribuir el trabajo entre varios contenedores.
Por ejemplo, durante los períodos de matrícula, el sitio web de Admisiones podría recibir muchas más visitas de lo habitual. En ese caso, se podrían agregar nuevas instancias de WordPress para atender las solicitudes y configurar HAProxy para distribuir el tráfico entre ellas.
También se contempla utilizar Docker Swarm para facilitar la administración y replicación de los contenedores en diferentes servidores.
Esta solución permitiría incorporar nuevos departamentos, alojar más aplicaciones y aumentar la capacidad de la plataforma conforme crezcan las necesidades institucionales, sin depender exclusivamente de un solo servidor.

Análisis de alta disponibilidad

Otro aspecto fundamental de la propuesta es garantizar que los sitios web de la universidad permanezcan disponibles, incluso cuando se presente una falla en alguno de los servidores.
Para ello, se propone ejecutar varias instancias de las aplicaciones dentro de contenedores Docker y distribuir las solicitudes mediante HAProxy.
Si uno de los servidores presenta un problema, el balanceador podrá detectar que la instancia no está respondiendo y dirigir las solicitudes hacia los otros servidores disponibles. Esto permitirá que los usuarios puedan continuar accediendo a los servicios sin depender de una única instancia.
Además, se plantea utilizar dos balanceadores HAProxy, uno principal y otro de respaldo, para evitar que el balanceador se convierta en un punto único de falla.
También será necesario mantener copias de seguridad de las bases de datos, utilizar almacenamiento persistente y configurar mecanismos de recuperación de los servicios. Asimismo, se recomienda distribuir los servidores entre diferentes zonas de disponibilidad de la nube, cuando el proveedor lo permita.
Con estas medidas se busca reducir las interrupciones y garantizar que los departamentos puedan continuar ofreciendo sus servicios mediante sus páginas web.

Análisis de seguridad

La seguridad es un aspecto importante porque la plataforma estará disponible desde Internet y será utilizada por diferentes departamentos de la universidad.
Por esta razón, se propone implementar HTTPS mediante certificados SSL/TLS para proteger la comunicación entre los usuarios y los sitios web. Esto permitirá cifrar la información transmitida y evitar que viaje en texto plano.
También se utilizarán firewalls para controlar el tráfico que ingresa a la infraestructura y limitar los accesos únicamente a los servicios necesarios. Los servidores, las bases de datos y los contenedores estarán ubicados en una red privada para evitar que cualquier usuario externo pueda acceder directamente a ellos.
En el caso de Docker, se establecerán permisos adecuados para los contenedores y se mantendrán actualizadas las imágenes utilizadas. Para WordPress será importante actualizar periódicamente el sistema, los complementos y los temas instalados, además de utilizar contraseñas seguras y asignar permisos según las responsabilidades de cada departamento.
También se implementarán copias de seguridad periódicas para proteger la información ante posibles fallos o pérdidas de datos.
Estas medidas permitirán reducir los riesgos de accesos no autorizados, ataques informáticos y vulnerabilidades que puedan afectar el funcionamiento de los sitios institucionales.



