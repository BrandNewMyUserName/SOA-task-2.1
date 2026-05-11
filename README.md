# Front-end Service

This project is a university task for the subject **Service-oriented architecture of software systems**.

## Overview

This service is a small Go web application that demonstrates server-side rendering with templates. It contains pages for a student list, a form, an about page, and a confirmation screen. The app runs on **http://localhost:8080**.

## How to launch

### Local run

1. Open a terminal in the `front-end` folder.
2. Make sure Go **1.18+** is installed.
3. Start the application:

```bash
go run cmd/web/main.go
```

4. Open **http://localhost:8080** in your browser.

### Docker run

A Dockerfile is available in this project. Build and run it from the `front-end` folder:

```bash
docker build -t front-end .
docker run -p 8080:8080 front-end
```

## Rules

- Run commands from the `front-end` project root.
- Keep port **8080** free before starting the service.
- If you change templates, restart the application to see updates.
- The `/submit` route expects a `POST` request.
- The `/students` page supports optional filtering with the `group` query parameter.
