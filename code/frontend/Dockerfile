# Two stages: build the static site, serve it with nginx. The design is a
# static frontend; anything that needs a server is the backend's.
FROM node:20-alpine AS build
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci --no-audit --no-fund --include=dev
COPY . .
# Built for publishing: every picture under /images/ gets copies a phone can
# take (picture-sizes.sh), and the site is told they are there and how wide
# each picture really is (picture-widths.sh, read by src/lib/sizes.ts).
RUN apk add --no-cache vips-tools >/dev/null
RUN sh picture-widths.sh public src/picture-widths.json
ENV VITE_PICTURE_SIZES=1
RUN npm run build
RUN sh picture-sizes.sh dist

FROM nginx:1.27-alpine
# nginx binds every address regardless; the line is kept because the scaffold
# guard (internal/tooling/scaffold_guard.go) requires it of every frontend
# Dockerfile, and an agent rewriting this file is refused without it.
ENV HOSTNAME=0.0.0.0
COPY --from=build /app/dist /usr/share/nginx/html
# How the site is served — compressed, cached, framed by nobody — is in
# nginx.conf beside this file.
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 3000
