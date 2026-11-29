ARG PNPM_VERSION=10.33.0
ARG NODE_VERSION=22.22.2

FROM node:${NODE_VERSION}-alpine AS development-dependencies-env
ARG PNPM_VERSION
RUN npm install -g pnpm@${PNPM_VERSION}
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml /app/
WORKDIR /app
RUN pnpm install --frozen-lockfile

FROM node:${NODE_VERSION}-alpine AS production-dependencies-env
ARG PNPM_VERSION
RUN npm install -g pnpm@${PNPM_VERSION}
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml /app/
WORKDIR /app
RUN pnpm install --frozen-lockfile --prod

FROM node:${NODE_VERSION}-alpine AS build-env
ARG PNPM_VERSION
ARG VITE_SUPABASE_URL
ARG VITE_SUPABASE_ANON_KEY
RUN npm install -g pnpm@${PNPM_VERSION}
COPY . /app/
COPY --from=development-dependencies-env /app/node_modules /app/node_modules
WORKDIR /app
RUN pnpm run build

FROM node:${NODE_VERSION}-alpine
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
COPY package.json pnpm-lock.yaml instrumentation.mjs /app/
COPY --from=production-dependencies-env /app/node_modules /app/node_modules
COPY --from=build-env /app/build /app/build
WORKDIR /app
USER appuser
# Invoke the real JS entry (not the .bin shell shim, which Node would mis-parse
# as JS) and load the OTEL instrumentation that `package.json`'s start script
# sets via NODE_OPTIONS.
CMD ["node", "--import", "./instrumentation.mjs", "node_modules/@react-router/serve/bin.js", "./build/server/index.js"]
