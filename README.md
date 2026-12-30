# starter

> `origo new` creates this app too, with the features you choose. This repository is its output
> for origo v0.6.0: send changes to [go-origo/origo](https://github.com/go-origo/origo).

## Start from this template

Click **Use this template**, clone your new repository, then run in it:

```sh
go install github.com/go-origo/origo/cmd/origo@v0.6.0
cp .env.example .env    # then fill in HASH_KEY and DRIVE_SIGNING_KEY: openssl rand -base64 32
origo dev --migrate
```

`go build -o starter .` builds it. Without `-o`, the name of the binary is the one of the `app`
directory, and the build fails.

An [origo](https://github.com/go-origo/origo) app on HTTP, CLI and SQLite.

```sh
origo dev --migrate     # migrate and serve, again on every change
origo route:list        # the commands and their bindings
origo hello --name Ada
origo check             # find mistakes without running the app
origo --                # serve once, without watching
```

- `main.go` runs `bootstrap.Options()`: the name of the app, its channels and settings.
- `routes/` registers the commands, with the
  HTTP routes under `/api`. Pages on other origins may call those paths, without cookies:
  `CORS` in `web.Config` changes who may.
- `hello/` is an example command with its test: copy it for the next one, and register it in
  `routes/`.
- More features and drivers are Go modules: https://go-origo.github.io/website/docs/how-to/add-a-module
  says how to add each.
- `database/migrations/` lists the migrations: `origo make:migration --register create_posts_table`
  writes one and adds it to `All`, `origo migrate` runs them against `DATABASE_URL`. An edit to
  one that ran needs `origo migrate:fresh`, which drops the data and runs them all again.

## Accounts

`accounts/` registers users and logs them in and out, with a session cookie. While
`origo dev --migrate` runs:

```sh
curl -c cookies --json '{"name":"Ada","email":"ada@example.com","password":"correct horse"}' \
  localhost:8080/api/register
curl -b cookies localhost:8080/api/me
```

Every command that clients reach says who may call it, or the app does not start: it takes the
user in a field with `ext:"auth"`, or goes behind `WithAuth()` or `Public()` in `routes/`.

## Settings

`.env` holds the settings of this machine and is not in the repository: after a clone, copy
`.env.example` to it and fill in the keys with `openssl rand -base64 32`. In production, set
the variables themselves.

The database is a file in `storage/`, so it needs no server, but the directory must exist where
the app runs. PostgreSQL needs only another URL:

```sh
DATABASE_URL=postgres://user:password@host:5432/starter
```
