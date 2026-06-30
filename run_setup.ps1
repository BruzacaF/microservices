<#
PowerShell setup script for the microservices workspace (Windows).
Usage: Open an elevated PowerShell terminal and run:
  powershell -ExecutionPolicy Bypass -File .\run_setup.ps1
This script attempts to install (via choco), generate protobuf Go stubs,
install protoc plugins, tidy & build modules, create init.sql and run MySQL docker.
#>
Set-StrictMode -Version Latest

function Confirm-Or-Exit($msg){
    if (-not (Read-Host "$msg ([Y]es/[N]o)") -match '^[Yy]'){
        Write-Host 'Aborted by user.'; exit 1
    }
}

$RepoRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition
Write-Host "Repo root: $RepoRoot"

# 1) Check prerequisites
Write-Host "\n== Verificando go, protoc, choco, docker =="
$goExists = (Get-Command go -ErrorAction SilentlyContinue) -ne $null
$protocExists = (Get-Command protoc -ErrorAction SilentlyContinue) -ne $null
$chocoExists = (Get-Command choco -ErrorAction SilentlyContinue) -ne $null
$dockerExists = (Get-Command docker -ErrorAction SilentlyContinue) -ne $null

Write-Host "go: $goExists, protoc: $protocExists, choco: $chocoExists, docker: $dockerExists"

# 2) Install Chocolatey (optional)
if (-not $chocoExists){
    Write-Host "Chocolatey não encontrado. É recomendável instalar para facilidade de instalação de pacotes."
    if (Read-Host 'Instalar Chocolatey agora? ([Y]es/[N]o)'){
        Set-ExecutionPolicy Bypass -Scope Process -Force
        [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
        iex ((New-Object Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))
        $env:Path += ";$env:ALLUSERSPROFILE\chocolatey\bin"
        $chocoExists = (Get-Command choco -ErrorAction SilentlyContinue) -ne $null
    } else {
        Write-Host 'Pulando instalação do Chocolatey. Você precisará instalar go/protoc manualmente se faltarem.'
    }
}

# 3) Install Go and protoc via choco if missing
if ($chocoExists){
    if (-not $goExists){
        Write-Host "Instalando Go via choco..."
        choco install -y golang || { Write-Error 'Falha ao instalar Go com choco'; }
        $env:Path += ";$env:USERPROFILE\go\bin"
        $goExists = (Get-Command go -ErrorAction SilentlyContinue) -ne $null
    }
    if (-not $protocExists){
        Write-Host "Instalando protoc via choco..."
        choco install -y protoc || { Write-Error 'Falha ao instalar protoc com choco'; }
        $protocExists = (Get-Command protoc -ErrorAction SilentlyContinue) -ne $null
    }
}

if (-not $goExists -or -not $protocExists){
    Write-Host 'Erro: go ou protoc ainda não estão disponíveis no PATH. Instale-os manualmente e reexecute o script.'
    exit 1
}

# 4) Ensure go bin in PATH for session
$gobin = Join-Path $env:USERPROFILE 'go\bin'
if (-not ($env:Path -match [regex]::Escape($gobin))){
    $env:Path = $env:Path + ";$gobin"
}

# 5) Install protoc plugins
Write-Host "\n== Instalando protoc-gen-go e protoc-gen-go-grpc =="
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

# 6) Run proto generator script
$protoScript = Join-Path $RepoRoot 'microservices-proto\run_proto.ps1'
if (Test-Path $protoScript){
    Write-Host "Executando: $protoScript"
    powershell -ExecutionPolicy Bypass -File $protoScript
} else {
    Write-Host "Script de geração não encontrado em $protoScript. Gerando com protoc diretamente."
    $outDir = Join-Path $RepoRoot 'microservices-proto\golang'
    New-Item -ItemType Directory -Path $outDir -Force | Out-Null
    Get-ChildItem -Path (Join-Path $RepoRoot 'microservices-proto') -Recurse -Filter *.proto | ForEach-Object {
        $p = $_.FullName
        Write-Host "protoc $_"
        protoc --proto_path="$($RepoRoot)\microservices-proto" --go_out=paths=source_relative:"$outDir" --go-grpc_out=paths=source_relative:"$outDir" "$p"
    }
}

# 7) go mod tidy and build
Write-Host "\n== go mod tidy & build =="
Push-Location $RepoRoot
try {
    go mod tidy
    go build ./...
} catch {
    Write-Error "Erro durante build: $_"
} finally { Pop-Location }

# 8) Create init.sql if missing
$initPath = Join-Path $RepoRoot 'init.sql'
if (-not (Test-Path $initPath)){
    Write-Host "Criando init.sql em $initPath"
    @"
CREATE DATABASE IF NOT EXISTS `order`;
CREATE DATABASE IF NOT EXISTS `payment`;
"@ | Out-File -FilePath $initPath -Encoding utf8
} else {
    Write-Host "init.sql já existe; pulando criação."
}

# 9) Start MySQL via Docker
if (-not $dockerExists){ Write-Host 'Docker não encontrado. Pule o passo de container ou instale o Docker.' }
else {
    $contName = 'microservices-mysql'
    $existing = docker ps -a --format '{{.Names}}' | Where-Object { $_ -eq $contName }
    if ($existing){
        Write-Host "Container $contName já existe. Pulando criação."
    } else {
        Write-Host "Criando container MySQL (senha: root)"
        docker run --name $contName -e MYSQL_ROOT_PASSWORD=root -p 3306:3306 -v "$initPath":/docker-entrypoint-initdb.d/init.sql:ro -d mysql:8 || { Write-Error 'Falha ao criar container MySQL'; }
    }
}

# 10) Final instructions
Write-Host "\n== Pronto =="
Write-Host "Gerados: microservices-proto/golang"
Write-Host "Para iniciar services: (em terminais separados)"
Write-Host "# Payment (terminal A)"
Write-Host "cd $RepoRoot\microservices\payment; $env:APPLICATION_PORT='3001'; $env:DB_HOST='host.docker.internal'; $env:DB_USER='root'; $env:DB_PASS='root'; go run cmd\main.go"
Write-Host "# Order (terminal B)"
Write-Host "cd $RepoRoot; $env:PAYMENT_SERVICE_URL='localhost:3001'; $env:DB_HOST='host.docker.internal'; $env:DB_USER='root'; $env:DB_PASS='root'; go run cmd\main.go"
Write-Host "Exemplo de verificação: curl -X POST http://localhost:3000/orders -H 'Content-Type: application/json' -d '{\"product_id\":1,\"amount\":100}'"
