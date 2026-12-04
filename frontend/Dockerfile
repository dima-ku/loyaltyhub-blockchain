# LoyaltyHub frontend image: build the app with Node, then serve dist/ with nginx on port 80.
# nginx also proxies /api to the team's API and /rpc to the local chain (deploy/nginx.conf).
FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:1.27-alpine
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
