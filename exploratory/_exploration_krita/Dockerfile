FROM ghcr.io/linuxserver/baseimage-kasmvnc:fedora40
ARG KRITA_VERSION
ENV TITLE=Krita

#RUN curl -L -o /krita.appimage https://download.kde.org/stable/krita/5.2.6/krita-5.2.6-x86_64.appimage \
 # && chmod +x /krita.appimage 
#RUN apt-get update && apt-get install -y \
 # python3-pip \
  #python3-flask \
  #&& apt-get clean
RUN dnf install -y krita vim python3-flask redis python-dotenv
# RUN python3-pip pip3 Flask  requests
    

# RUN apk add py3-pip py3-flask   
# o correto e /usr/share/krita/pykrita/

COPY ./extension_template /usr/share/krita/pykrita/extension_template
COPY ./extension_template.desktop /usr/share/krita/pykrita/extension_template

COPY ./extension_template ~/.local/share/krita/pykrita/extension_template
COPY ./extension_template.desktop ~/.local/share/krita/pykrita/extension_template.desktop
COPY ./root/ /
COPY ./kritarc  ~/.config/kritarc
WORKDIR /app
COPY . . 

# ports and volumes
EXPOSE 3000

VOLUME /config


