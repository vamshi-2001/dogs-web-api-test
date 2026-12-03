# Dogs Web API

A Go web app for viewing and managing dog breeds and their sub-breeds.

- **Live app:** https://dogs-web-api-test.onrender.com/
- **Source code:** https://github.com/vamshi-2001/dogs-web-api-test

## Use the app

Open the live app in a browser to view the breed list. Add a breed using the
form, or edit a breed or its comma-separated sub-breeds in the list and select
**Save**. Select **Delete** to remove a breed. Changes are saved to the JSON
data file.

For changes to survive a hosted instance restart or redeploy, configure the
host to store that file on persistent storage.

## Run locally

Requires Go 1.25 or newer.

```powershell
go run .
```

Open http://localhost:8080. By default, the app reads and writes `dogs.json`
in the current directory. To use another file, set `DOGS_FILE` before starting
the app:

```powershell
$env:DOGS_FILE = "C:\data\dogs.json"
go run .
```

## Run with Docker

Docker is included as the deployment build configuration. A named volume keeps
edits when the container is replaced:

```powershell
docker build -t dogapp .
docker volume create dogapp-data
docker run -d --name dogapp --restart unless-stopped -p 8080:8080 --mount source=dogapp-data,target=/data dogapp
```

Open http://localhost:8080.

## Test

```powershell
go test ./...
```
