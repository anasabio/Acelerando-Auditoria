# 🧩 Motor de Agregação Concorrente em Go

## Este projeto implementa um motor de agregação de logs em Go, focado em concorrência, paralelismo e performance, processando milhares de arquivos JSON de forma segura e escalável.

# 📦 Funcionalidades

##### ⚙️ Processamento síncrono de logs (baseline)

##### 🚀 Processamento concorrente com goroutines

##### ⚠️ Demonstração prática de data race

##### 🔐 Correção de concorrência com sync.Mutex

##### 🧵 Pipeline concorrente com Worker Pool

##### 📊 Agregação de eventos e contagem de erros

##### ⏱️ Comparação de performance entre abordagens

###### 🧪 Detecção de condições de corrida com -race

# 🛠️ Tecnologias Utilizadas

#### Go (Golang)

#### Goroutines e Channels

#### sync.WaitGroup

#### sync.Mutex / sync.RWMutex

#### Worker Pool (Fan-Out / Fan-In)

#### Leitura de arquivos com bufio.Scanner

#### Parsing de JSON (encoding/json)

#### Medição de performance (time.Since)

# 🗂️ Estrutura do Projeto
go-log-aggregator/
├── main.go
├── report.go
├── event.go
├── generator.go
└── logs/            # Arquivos de log JSON gerados automaticamente

# 🚀 Como Executar

#### Certifique-se de ter o Go instalado (versão 1.20+ recomendada):

#### go run .

#### 🧪 Verificando Concorrência (Data Race)

#### Para validar a segurança do código concorrente:

#### go run -race .


#### As abordagens Síncrona, Mutex e Pipeline passam sem erros

#### A abordagem Concorrente Ingênua gera DATA RACE propositalmente

# ⏱️ Performance

##### O programa executa automaticamente:

##### Processamento síncrono

##### Concorrência ingênua

##### Concorrência com mutex

##### Pipeline com worker pool

##### E imprime o tempo de execução de cada abordagem para comparação.

# 📄 Licença

##### Este projeto é open-source e pode ser utilizado para fins educacionais, estudos de concorrência em Go e portfólio profissional.

Adaptar para descrição de vaga Go Backend

Criar badges (Go, License, Concurrency)
