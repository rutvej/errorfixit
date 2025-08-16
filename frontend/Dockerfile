FROM node:20-alpine AS build
WORKDIR /app
COPY package.json package-lock.json* ./
# Use legacy-peer-deps to avoid ERESOLVE failures in CI/container builds
RUN npm ci --legacy-peer-deps --silent || npm install --legacy-peer-deps
COPY . .
RUN npm run build

FROM node:20-alpine
WORKDIR /app
COPY --from=build /app /app
EXPOSE 3000
CMD ["npm","run","dev"]
