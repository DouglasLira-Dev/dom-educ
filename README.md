# DOM Educ

Ferramenta **local-first** de consulta aos Diários Oficiais do Recife.

Roda como um único executável Go, sem servidor externo, com banco SQLite + FTS5 embutido. O frontend é HTML/CSS/JS puro, servido pelo próprio binário.

## Estado atual

**Fase 1: Fundação + Indexação** (em construção)

Nesta fase, o progama lê uma pasta de arquivos `.txt` do DOM, extrai metadados (data, edição), segmenta os atos (decretos, portarias, etc.) e popula um banco SQLite com índice full-text. ainda **sem interface web**.

## Requisitos

- Go 1.27.4 ou superior
- Nenhuma dependência externa (o driver SQLite é puro Go, sem CGO)

## Como compilar

```bash
git clone https://github.com/DouglasLira-Dev/dom-educ.git
cd dom-educ

go build -o dom-educ ./cmd/dom-educ
```
No windows, o binário sai como `dom-educ.exe`.

## Como usar (Fase 1)

1. **Coloque os arquivos `.txt` na pasta**
Por padrão, o programa espera os arquivos em `./data/DOM/`, organizados por **ano** e **mês**:
```
dom-educ/
|-- data/
|   `-- DOM/
|       |- 2001
|       |- 2002
|       |- ....
```
A varredura é **recursiva**: qualquer `.txt`em qualquer subpasta de `data/DOM` será indexado. A organização por ano/mês é só convenção, o indexador não depende dela para funcionar (a data vem do nome do arquivo).

Formatos de nome aceitos (a data vem do nome do arquivo):

- `YYYY-MM-DD.txt`
- `YYYY-MM-DD_edNNN.txt` (o `edNNN` tem prioridade sobre a extração do cabeçalho)

2. **Indexar**
```bash
./dom-educ --index
```
Saída espera ao final:
```bash
Indexação concluída: 342 documentos, 18750 atos, 12s
```

3. **Inspecionar o banco (opcional)**
Com o `sqlite3` instalado:
```bash
sqlite3 data/DOM/
```

## Licença

Uso interno. Sem licença pública definida ainda.
