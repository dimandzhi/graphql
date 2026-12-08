ARG ALPINE_VERSION=3.24
ARG GOLANG_VERSION=1.27.4
ARG DOCKER_VERSION

# ----------------------------------------------------------------------------------

# Source of Docker client only (static binary), without daemon. CLI plugins (buildx, compose) are host's ones,
# mounted by devcontainer (.devcontainer/docker-compose.yml).
FROM docker:${DOCKER_VERSION}-cli-alpine${ALPINE_VERSION} AS docker-cli

# ----------------------------------------------------------------------------------------------------------------------

FROM golang:${GOLANG_VERSION}-alpine${ALPINE_VERSION}

ENV PATH="/home/${USERNAME}/bin:${PATH}"

RUN apk add --no-cache \
        bash \
        bash-completion \
        git \
        openssh-client \
        build-base \
        git-bash-completion \
        sudo \
    && mkdir -p /etc/skel \
    && touch /etc/skel/.bashrc \
    && echo "source /usr/share/bash-completion/completions/git" >> /etc/skel/.bashrc

COPY --from=docker-cli /usr/local/bin/docker /usr/local/bin/docker

ARG USERNAME
ARG USER_ID
ARG GROUP_ID
ARG DOCKER_GROUP_ID

RUN addgroup -g ${GROUP_ID} ${USERNAME} \
	&& adduser -S -D -u ${USER_ID} -G ${USERNAME} ${USERNAME} \
	&& echo "${USERNAME} ALL=(root) NOPASSWD:ALL" > /etc/sudoers.d/${USERNAME} \
	&& chmod 0440 /etc/sudoers.d/${USERNAME} \
	&& cd /home/${USERNAME} \
	&& mkdir -p -m0755 src \
	&& echo "export PATH=\${HOME}/bin:\${PATH}" > .bashrc \
	&& chown -R ${USER_ID}:${GROUP_ID} src .bashrc \
	&& install -m 644 /dev/null .gitconfig \
    && addgroup -g ${DOCKER_GROUP_ID} docker \
    && adduser ${USERNAME} docker

RUN sudo -u ${USERNAME} whoami \
    && go install honnef.co/go/tools/cmd/staticcheck@latest \
    && go install golang.org/x/tools/gopls@latest \
    && go install github.com/go-delve/delve/cmd/dlv@latest
