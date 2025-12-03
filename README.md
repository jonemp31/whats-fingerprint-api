# Whats Fingerprint API

API para geração de fingerprints realistas de dispositivos para uso com WhatsApp Multi-Device.

## 🎯 Objetivo

Fornecer fingerprints de dispositivos reais (Android, iOS, Windows) para criar instâncias do WhatsApp com características únicas, reduzindo o risco de detecção e banimento.

## 🚀 Características

- **Pool de Dispositivos Reais**: Baseado em fingerprints capturadas de dispositivos reais
- **3 Plataformas**: Android, iOS e Windows
- **Randomização Inteligente**: Gera variações realistas mantendo coerência
- **API REST Simples**: Integração fácil com N8N ou qualquer ferramenta
- **Validação**: Verifica combinações impossíveis de hardware/software

## 📋 Endpoints

### Health Check
```bash
GET /health
```

### Obter Fingerprint Aleatória
```bash
GET /api/v1/fingerprint/random?platform=android
GET /api/v1/fingerprint/random?platform=ios
GET /api/v1/fingerprint/random?platform=windows
GET /api/v1/fingerprint/random  # Plataforma aleatória
```

### Gerar Fingerprint Customizada
```bash
GET /api/v1/fingerprint/generate?platform=android
```

### Obter Fingerprint Realista (Recomendado)
```bash
GET /api/v1/fingerprint/realistic?platform=android
```

### Estatísticas do Pool
```bash
GET /api/v1/fingerprint/stats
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
```bash
cd whats-fingerprint-api
go mod download
go run main.go
```

A API estará disponível em `http://localhost:3000`

### Docker
```bash
docker build -t whats-fingerprint-api .
docker run -p 3000:3000 whats-fingerprint-api
```

## 📖 Exemplo de Uso com N8N

1. **HTTP Request Node**: GET `http://localhost:3000/api/v1/fingerprint/realistic?platform=android`
2. **Captura JSON** da fingerprint gerada
3. **HTTP Request Node**: POST para WhatsMiau API `/v1/instance/create` incluindo a fingerprint

## 🎯 Integração com WhatsMiau

```json
POST http://localhost:8080/v1/instance/create
{
  "instanceName": "instance-001",
  "webhook": "https://seu-webhook.com",
  "deviceFingerprint": {
    // JSON retornado pela Fingerprint API
  }
}
```

## 📊 Estrutura do Pool

Pool massivo com **2,170 fingerprints únicas**:
- **2,156 Android** (11+ fabricantes, 2,000+ modelos únicos)
  - **Samsung**: Galaxy S24, S23, S22, S21, S10, Note 20
  - **Xiaomi**: Redmi Note 9/8/7, Mi 11, Mi 10, Poco F3
  - **Google**: Pixel 9 Pro, Pixel 9, Pixel 8
  - **Motorola**: Moto G, Moto Z4, Moto Edge
  - **OnePlus**: 9, 8, 7T
  - **Huawei**: P30, P20, Mate 20
  - **Oppo, Vivo, LG, Nokia** e outros
  
- **7 iOS** (iPhone 11 até iPhone 16 Pro Max)
  - Versões iOS 11.0 até 18.3.2
  
- **7 Windows** (Desktop PCs)
  - Chrome 70.x até 143.x

### 🎯 Origem dos Dados:
- **3 dispositivos base** capturados com IPFighter (100% reais)
- **2,147 Android** User-Agents reais de dispositivos genuínos
- **153 iOS** User-Agents de iPhones reais
- **519 Windows** User-Agents de PCs reais
- **Versões de navegadores**: 8 Chrome Android + 6 Chrome Windows + 6 Safari iOS

### 📈 Cobertura:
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
