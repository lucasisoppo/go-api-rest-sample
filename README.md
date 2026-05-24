# Go API REST Sample

Aplicacao modelo de API REST em Go usando PostgreSQL como banco de dados. O projeto demonstra uma estrutura simples com rotas, handlers, middleware, conexao com banco via GORM e um ambiente local com Docker Compose.

## Tecnologias

- Go 1.25
- PostgreSQL em container Docker
- pgAdmin em container Docker
- Gorilla Mux para declaracao das rotas HTTP e parametros de rota
- Gorilla Handlers para configuracao de CORS
- GORM como ORM para conexao e operacoes no PostgreSQL
- Driver `gorm.io/driver/postgres`
- `net/http` como servidor HTTP
- `encoding/json` para serializacao e leitura de payloads JSON

## Estrutura

```text
.
├── controllers/      # Handlers HTTP da API
├── database/         # Configuracao da conexao com PostgreSQL
├── middleware/       # Middlewares HTTP compartilhados
├── migration/        # Script SQL executado ao inicializar o Postgres
├── models/           # Structs usadas pela aplicacao
├── routes/           # Registro das rotas e configuracao do servidor
├── docker-compose.yml
├── go.mod
└── main.go
```

## Caracteristicas Tecnicas

Ao iniciar, `main.go` chama `database.ConectaBanco()` para abrir a conexao com PostgreSQL e depois registra o servidor HTTP com `routes.HandleRequest()`.

As rotas sao configuradas com `gorilla/mux`, que permite declarar metodos HTTP e parametros como `/api/personalidades/{id}`. O servidor escuta na porta `8000`.

O middleware `ContentTypeMiddleware` adiciona o header `Content-Type: application/json` em todas as respostas processadas pelo router.

O pacote `gorilla/handlers` e usado para habilitar CORS. Atualmente a configuracao aceita qualquer origem com `AllowedOrigins([]string{"*"})`, o que facilita o uso local com frontends em outra porta.

Os controllers funcionam como handlers HTTP: recebem `http.ResponseWriter` e `*http.Request`, leem parametros da URL com `mux.Vars`, decodificam JSON do body quando necessario e respondem usando `json.NewEncoder`.

O acesso ao banco e feito com GORM atraves da variavel compartilhada `database.DB`. A string de conexao atual aponta para um PostgreSQL local na porta `5432`, usando usuario, senha e database `root`.

## Subindo o Banco com Docker

Na raiz do projeto, execute:

```bash
docker compose up -d
```

O Compose sobe:

- PostgreSQL em `localhost:5432`
- pgAdmin em `http://localhost:54321`

Credenciais do PostgreSQL:

```text
user: root
password: root
database: root
port: 5432
```

Credenciais do pgAdmin:

```text
email: teste@teste.com
password: 123456
```

Na primeira inicializacao do container, o arquivo `migration/docker-db.sql` cria a tabela `personalidades` e insere dados de exemplo.

Para acompanhar os logs:

```bash
docker compose logs -f
```

Para parar os containers:

```bash
docker compose down
```

## Rodando a Aplicacao Go

Com o PostgreSQL em execucao, rode:

```bash
go run main.go
```

A API ficara disponivel em:

```text
http://localhost:8000
```

## Exemplo de Uso

Listar personalidades:

```bash
curl http://localhost:8000/api/personalidades
```

Exemplo de resposta:

```json
[
  {
    "id": 1,
    "nome": "Deodato Petit Wertheimer",
    "historia": "..."
  }
]
```

## Observacoes

Este projeto e uma aplicacao de modelo. Por isso, as configuracoes estao simples e diretas, incluindo credenciais fixas no Docker Compose e string de conexao no codigo.
