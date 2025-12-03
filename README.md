# 🔐 Whats Fingerprint API

API para geração de fingerprints realistas de dispositivos para uso com WhatsApp Multi-Device.

## 🎯 Objetivo

Fornecer fingerprints de dispositivos reais (Android, iOS, Windows) com **sistema de pool gerenciado**, cooldown de 90 dias e **dashboard em tempo real** para monitoramento.

## ✨ Características

- **Pool SQLite Gerenciado**: Sistema inteligente com cooldown de 90 dias
- **Distribuição Automática**: 40% Android, 10% iOS, 35% Notebook, 15% Desktop
- **Dashboard Interativo**: Interface web com estatísticas em tempo real
- **3 Plataformas**: Android, iOS e Windows (Notebook/Desktop)
- **Limpeza Automática**: Remove fingerprints não usadas há 180+ dias
- **API REST Completa**: Integração fácil com N8N, WhatsApp libs ou qualquer ferramenta
- **Docker Ready**: Imagem otimizada para deploy em produção

## 🐳 Deploy Rápido

### Docker (Local):
```bash
docker run -d \
  --name fingerprint-api \
  -p 3000:3000 \
  -v $(pwd)/data:/app/data \
  jondevsouza31/whats-fingerprint-api:latest
```

### Portainer (Swarm):
1. Acesse Portainer → `Stacks` → `Add stack`
2. Cole o conteúdo de [`docker-stack.yml`](docker-stack.yml)
3. Clique em `Deploy the stack`
4. Acesse: `http://SEU_IP:3000`

**📖 Guia completo**: [DEPLOY.md](DEPLOY.md)

## 📊 Dashboard

Acesse `http://localhost:3000` para visualizar:
- Total de fingerprints no pool (máx: 10.000)
- Slots disponíveis
- Fingerprints criadas hoje
- Fingerprints nunca usadas
- Últimas 10 fingerprints com detalhes completos
- Auto-refresh a cada 10 segundos
- Botão para gerar teste

## 📋 Endpoints

### Dashboard
```bash
GET /                              # Interface web
```

### Health Check
```bash
GET /health
```

### Pool Gerenciado (Recomendado) 🎯
```bash
GET /api/v1/fingerprint/auto       # Pega do pool ou cria nova
                                   # Distribuição: 40% Android, 10% iOS, 
                                   # 35% Notebook, 15% Desktop
```

### Consultas do Pool
```bash
GET /api/v1/fingerprint/recent?limit=10     # Últimas N criadas
GET /api/v1/fingerprint/pool/stats          # Estatísticas detalhadas
GET /api/v1/fingerprint/stats               # Stats básicas
```

### Geração Manual (Sem Pool)
```bash
GET /api/v1/fingerprint/random?platform=android
GET /api/v1/fingerprint/generate?platform=android
GET /api/v1/fingerprint/realistic?platform=android
```

### Validar Fingerprint
```bash
POST /api/v1/fingerprint/validate
Content-Type: application/json

{
  "deviceId": "android-001",
  "platform": "android",
  ...
}
```

## 🔧 Instalação

### Requisitos
- Go 1.21+

### Rodando Localmente
## 🛠️ Desenvolvimento Local

### Go (Local)
```bash
git clone https://github.com/jonemp31/whats-fingerprint-api.git
cd whats-fingerprint-api
go mod download
go run main.go
```

A API estará disponível em `http://localhost:3000`

### Docker (Local)
```bash
docker pull jondevsouza31/whats-fingerprint-api:latest
docker run -d -p 3000:3000 -v $(pwd)/data:/app/data jondevsouza31/whats-fingerprint-api:latest
```

## 📖 Exemplo de Uso com N8N

### 1. Obter Fingerprint do Pool
```
HTTP Request Node
GET http://localhost:3000/api/v1/fingerprint/auto
```

### 2. Criar Instância WhatsApp
```
HTTP Request Node
POST http://seu-whatsmiau:8080/v1/instance/create
Body:
{
  "instanceName": "instance-{{ $json.fingerprint.device_id }}",
  "webhook": "https://seu-webhook.com",
  "deviceFingerprint": {{ $json.fingerprint }}
}
```

## 🎯 Integração com WhatsMiau

```json
POST http://localhost:8080/v1/instance/create
{
  "instanceName": "instance-001",
  "webhook": "https://seu-webhook.com",
  "deviceFingerprint": {
    // JSON retornado pela Fingerprint API (/auto endpoint)
  }
}
```

## 📊 Sistema de Pool

### Funcionamento:
1. **Prioridade 1**: Retorna fingerprint nunca usada (usage_count = 0)
2. **Prioridade 2**: Retorna fingerprint com cooldown expirado (90+ dias)
3. **Prioridade 3**: Cria nova fingerprint (se pool < 10.000)
4. **Limite**: Máximo de 10.000 fingerprints no pool

### Distribuição Automática:
- 🤖 **40% Android** (11+ fabricantes, 2.000+ modelos)
- 🍎 **10% iOS** (iPhone 11 até iPhone 16 Pro Max)
- 💻 **35% Windows Notebook**
- 🖥️ **15% Windows Desktop**

### Limpeza Automática:
- Executa diariamente
- Remove fingerprints não usadas há **180+ dias**
- Apenas se pool > 10.000 (mantém sempre 10k)

### 🎯 Origem dos Dados:
- **Android**: 4.4 até 15 (última versão)
- **Chrome**: 52.x até 143.x
- **iOS**: 11.0 até 18.3.2
- **Safari**: 18.0 até 26.1

Cada fingerprint possui hashes únicos de Canvas, WebGL, Audio e Fonts, garantindo unicidade total.

Para expandir o pool, adicione User-Agents em:
- `data/real_user_agents.json` - Android
- `data/real_ios_agents.json` - iOS  
- `data/real_windows_agents.json` - Windows
- `data/browser_versions.json` - Versões de navegadores

## 🔒 Segurança

- Fingerprints são clonadas (não modifica pool original)
- Hashes únicos gerados para cada requisição
- Timestamps atualizados automaticamente
- Validação de combinações impossíveis

## 📝 Licença

MIT

## 👥 Contribuindo

Para adicionar novos dispositivos ao pool:
1. Capture fingerprint real usando IPFighter ou similar
2. Adicione ao arquivo `data/{platform}_pool.json`
3. Reinicie a API

---

**Desenvolvido para integração com WhatsMiau-Jon**
