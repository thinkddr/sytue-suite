# syntax=docker/dockerfile:1
# Sytue Suite — TODO EN UN CONTENEDOR ==========================================
# La suite completa dentro de un solo contenedor: un Docker interno (Docker in
# Docker) ejecuta ./sytue-deploy --mode servidor y levanta todos los servicios.
# Ventaja: en el anfitrión solo hay UN contenedor y UN volumen de datos.
# Coste: necesita --privileged (lo exige Docker in Docker) y la primera
# arrancada construye las imágenes dentro (20-60 min).
#
#   docker build -f deploy/todo-en-uno/Dockerfile -t sytue-suite .
#   docker run -d --name sytue --privileged --restart unless-stopped \
#     -p 80:80 -p 443:443 -p 7881:7881 -p 50000-50100:50000-50100/udp \
#     -v sytue-datos:/datos -e SYTUE_DOMINIO=suite.miempresa.eu \
#     -e SYTUE_ACME_EMAIL=admin@miempresa.eu sytue-suite
#
# Variables (las mismas preguntas que el asistente):
#   SYTUE_DOMINIO      dominio raíz (por defecto suite.localhost: pruebas en este equipo)
#   SYTUE_TLS          letsencrypt | interno (por defecto: interno con *.localhost,
#                      letsencrypt con cualquier otro dominio)
#   SYTUE_ACME_EMAIL   correo para Let's Encrypt
#   SYTUE_PROPIETARIO  correo del propietario inicial (admin@<dominio>)
#   SYTUE_ORGANIZACION organización inicial
#   SYTUE_USUARIOS     uno (solo el propietario) | varios (equipo por invitación; por defecto)
#   SYTUE_REGISTRO_ABIERTO  true: con «varios», cualquiera puede crearse cuenta en /signup
#   SYTUE_IP_MEDIOS    IP que anuncian las videollamadas (en una red local, la de
#                      este equipo; en Internet se descubre sola)
#   SYTUE_EXTRA        opciones extra para ./sytue-deploy (p. ej. "--sin-erp --sin-devx")
# Todo lo que hay que conservar (imágenes, bases de datos, .env, certificados)
# vive en /datos: borrar el contenedor no borra la suite; borrar el volumen, sí.

# mkcert (certificados internos), compilado aquí y no de Alpine: el paquete no está en
# todas sus versiones, y al cambiar la de docker:29-dind esta imagen dejó de construirse
# («mkcert (no such package)», 2026-12-26). El mismo Go que los servicios.
FROM golang:1.27.5@sha256:ccd523e6cd65ed286bca5101102192dae1e801ee758c6a9cc4fe2555664e460c AS mkcert
RUN CGO_ENABLED=0 GOBIN=/out go install -trimpath -ldflags="-s -w" filippo.io/mkcert@v1.4.4

FROM docker:29-dind

RUN apk add --no-cache bash coreutils curl findutils grep make nss-tools openssl perl python3 sed tini
COPY --from=mkcert /out/mkcert /usr/local/bin/mkcert

WORKDIR /opt/sytue-suite
COPY . .
COPY deploy/todo-en-uno/arranque.sh /usr/local/bin/sytue-arranque
RUN chmod 755 /usr/local/bin/sytue-arranque sytue-deploy && mkcert -version

VOLUME /datos
EXPOSE 80 443 7881 50000-50100/udp
HEALTHCHECK --interval=30s --timeout=10s --start-period=60m --retries=5 \
  CMD test -f /run/sytue-lista && wget -q --no-check-certificate -O /dev/null --header "Host: one.${SYTUE_DOMINIO:-suite.localhost}" https://127.0.0.1/ || exit 1
ENTRYPOINT ["/sbin/tini", "--", "sytue-arranque"]
