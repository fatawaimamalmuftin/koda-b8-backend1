```mermaid
erDiagram

User {
    id serial PK
    email varchar not null unique
    pass varchar not null 
    createdat timestamp not null
    updatedat timestamp not null
}

```