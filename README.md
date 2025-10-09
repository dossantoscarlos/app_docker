# Visão Geral do Projeto

Este repositório contém o código-fonte de uma aplicação web simples desenvolvida em Go. A aplicação é containerizada com Docker e estruturada para ser uma API de fácil extensibilidade, seguindo princípios de arquitetura limpa.

## Visão Geral

Para o público geral, este projeto pode ser visto como o esqueleto de um serviço web. Ele é a base sobre a qual novas funcionalidades, como autenticação de usuários, listagem de produtos ou qualquer outra operação que uma aplicação moderna precise, podem ser construídas. Atualmente, ele possui um endpoint de exemplo que retorna uma mensagem "Olá, Mundo!" e uma estrutura inicial para autenticação de usuários.

## Visão Técnica

Para desenvolvedores, este projeto serve como um ponto de partida para a criação de microserviços ou APIs em Go. Ele utiliza a biblioteca padrão `net/http` para a criação do servidor e uma estrutura de diretórios que promove a separação de responsabilidades (Controllers, Services, Domain, etc.). A aplicação é totalmente containerizada, facilitando o desenvolvimento e o deploy em qualquer ambiente que suporte Docker.

---

## Estrutura de Pastas

A estrutura de pastas do projeto é organizada da seguinte forma para promover a modularidade e a separação de conceitos:

```
/
├───.dockerignore
├───.gitignore
├───compose.yaml
├───Dockerfile
├───go.mod
├───README.md
├───api/
├───cmd/
│   └───server/
│       └───main.go
├───configs/
│   └───db/
│       └───password.txt
├───internal/
│   ├───caseUse/
│   │   └───auth.go
│   ├───controller/
│   │   ├───hello_controller.go
│   │   └───user_controller.go
│   ├───domain/
│   │   └───entities/
│   │       ├───password.go
│   │       └───user.go
│   ├───infra/
│   │   └───routers/
│   │       └───router.go
│   └───service/
│       └───user_service.go
├───pkg/
├───scripts/
└───test/
```

---

## Referência de Funções

A tabela abaixo detalha a responsabilidade de cada diretório principal dentro do projeto:

| Caminho | Descrição |
| :--- | :--- |
| `api/` | Contém arquivos de definição da API, como especificações OpenAPI/Swagger. |
| `cmd/server/main.go` | Ponto de entrada da aplicação. É aqui que o servidor web é iniciado. |
| `configs/` | Armazena arquivos de configuração, como senhas de banco de dados e chaves de API. |
| `internal/caseUse/` | Contém a lógica de negócio para casos de uso específicos, como a autenticação. |
| `internal/controller/` | Responsável por receber as requisições HTTP e chamar os serviços correspondentes. |
| `internal/domain/entities/`| Define as estruturas de dados (entidades) centrais da aplicação, como `User` e `Password`. |
| `internal/infra/routers/` | Gerencia o roteamento das requisições HTTP para os controllers apropriados. |
| `internal/service/` | Implementa a lógica de negócio principal da aplicação. |
| `pkg/` | Destinado a código reutilizável que pode ser compartilhado com outros projetos. |
| `scripts/` | Contém scripts para automação de tarefas, como build, deploy ou migrações. |
| `test/` | Armazena os testes da aplicação. |
| `compose.yaml` | Arquivo do Docker Compose para orquestrar a execução dos contêineres da aplicação. |
| `Dockerfile` | Define as instruções para construir a imagem Docker da aplicação Go. |

---

## Como Construir e Executar

Para construir e executar a aplicação, você precisa ter o Docker e o Docker Compose instalados. Com eles configurados, execute o seguinte comando na raiz do projeto:

```bash
docker compose up --build
```

A aplicação estará disponível em `http://localhost:8080`.

### Endpoints

*   **`GET /hello`**: Retorna uma mensagem `Hello World` em formato JSON.
