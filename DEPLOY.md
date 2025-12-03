# 🚀 Deploy no Portainer (Docker Swarm)

## 📋 Pré-requisitos

- Docker Swarm inicializado
- Portainer instalado e configurado
- Acesso ao repositório Docker Hub: `jondevsouza31/whats-fingerprint-api`

## 🔧 Opção 1: Deploy via Portainer UI

### Passo a Passo:

1. **Acesse o Portainer**
   - Faça login no Portainer
   - Selecione seu ambiente Swarm

2. **Criar Nova Stack**
   - Menu lateral: `Stacks` → `Add stack`
   - Nome da stack: `whats-fingerprint-api`

3. **Cole o Conteúdo**
   - Copie o conteúdo de `docker-stack.yml`
   - Cole no editor web do Portainer

4. **Deploy**
   - Clique em `Deploy the stack`
   - Aguarde a inicialização (cerca de 30-40 segundos)

5. **Verificar Status**
   - Acesse: `http://SEU_IP:3000`
   - Dashboard: `http://SEU_IP:3000`
   - Health: `http://SEU_IP:3000/health`

---

## 🐳 Opção 2: Deploy via CLI

```bash
# 1. Inicializar Swarm (se ainda não iniciado)
docker swarm init

# 2. Deploy da stack
docker stack deploy -c docker-stack.yml fingerprint-api

# 3. Verificar serviços
docker stack services fingerprint-api

# 4. Ver logs
docker service logs fingerprint-api_fingerprint-api -f

# 5. Escalar (se necessário)
docker service scale fingerprint-api_fingerprint-api=2
```

---

## 📊 Recursos Configurados

### Limites:
- **CPU**: 0.5 core (máximo) / 0.25 core (reservado)
- **RAM**: 512 MB (máximo) / 256 MB (reservado)

### Volumes:
- `fingerprint_data`: Armazena o banco SQLite em `/app/data`
- **Persistente**: Dados não são perdidos em restart/update

### Network:
- `fingerprint_network`: Rede overlay isolada
- Tipo: `overlay` (compatível com Swarm)

### Health Check:
- Verifica `/health` a cada 30 segundos
- 3 tentativas antes de considerar unhealthy
- Start period: 40 segundos

---

## 🔄 Atualizações

### Atualizar para nova versão:

**Via Portainer:**
1. Vá em `Stacks` → `whats-fingerprint-api`
2. Clique em `Editor`
3. Altere a tag da imagem: `latest` → `v1.1` (ou mantenha `latest`)
4. Clique em `Update the stack`

**Via CLI:**
```bash
# Atualizar para última versão
docker service update --image jondevsouza31/whats-fingerprint-api:latest fingerprint-api_fingerprint-api

# Forçar pull de nova imagem
docker service update --force --image jondevsouza31/whats-fingerprint-api:latest fingerprint-api_fingerprint-api
```

---

## 🌐 Deploy com Traefik (Reverse Proxy)

Se você usa Traefik como reverse proxy:

1. Use o arquivo `docker-stack-traefik.yml`
2. Edite o domínio:
   ```yaml
   - "traefik.http.routers.fingerprint-api.rule=Host(`fingerprint.seudominio.com`)"
   ```
3. Certifique-se que a rede `traefik_public` existe:
   ```bash
   docker network create --driver=overlay traefik_public
   ```

---

## 🔍 Monitoramento

### Verificar status do serviço:
```bash
docker stack ps fingerprint-api
```

### Ver logs em tempo real:
```bash
docker service logs -f fingerprint-api_fingerprint-api
```

### Estatísticas de uso:
```bash
docker stats $(docker ps -q --filter "name=fingerprint-api")
```

### Inspecionar serviço:
```bash
docker service inspect fingerprint-api_fingerprint-api --pretty
```

---

## 🐛 Troubleshooting

### Serviço não inicia:
```bash
# Ver logs detalhados
docker service logs fingerprint-api_fingerprint-api --tail 100

# Verificar eventos
docker service ps fingerprint-api_fingerprint-api --no-trunc
```

### Banco de dados não persiste:
```bash
# Verificar se volume foi criado
docker volume ls | grep fingerprint

# Inspecionar volume
docker volume inspect fingerprint-api_fingerprint_data
```

### Health check falha:
```bash
# Verificar se wget está disponível na imagem
docker exec $(docker ps -q --filter "name=fingerprint-api") wget --spider http://localhost:3000/health

# Testar manualmente
curl http://localhost:3000/health
```

### Porta já em uso:
- Edite a stack e altere a porta: `- "3001:3000"`
- Ou pare o serviço que está usando a porta 3000

---

## 📈 Endpoints Disponíveis

### Dashboard:
- `http://SEU_IP:3000` - Interface web com estatísticas

### API:
- `GET /health` - Health check
- `GET /api/v1/fingerprint/auto` - Gera fingerprint do pool
- `GET /api/v1/fingerprint/recent?limit=10` - Últimas fingerprints
- `GET /api/v1/fingerprint/pool/stats` - Estatísticas do pool
- `GET /api/v1/fingerprint/random?platform=android` - Gera aleatória
- `POST /api/v1/fingerprint/validate` - Valida fingerprint

---

## 🔐 Segurança (Opcional)

Para adicionar autenticação básica via Traefik:

```yaml
labels:
  - "traefik.http.middlewares.fingerprint-auth.basicauth.users=admin:$$apr1$$..."
  - "traefik.http.routers.fingerprint-api.middlewares=fingerprint-auth"
```

Gerar senha:
```bash
htpasswd -nb admin suasenha
```

---

## 📝 Backup do Banco de Dados

### Criar backup:
```bash
# Encontrar o volume
docker volume inspect fingerprint-api_fingerprint_data

# Copiar database
docker run --rm -v fingerprint-api_fingerprint_data:/data -v $(pwd):/backup alpine tar czf /backup/fingerprint-backup.tar.gz /data
```

### Restaurar backup:
```bash
docker run --rm -v fingerprint-api_fingerprint_data:/data -v $(pwd):/backup alpine sh -c "cd /data && tar xzf /backup/fingerprint-backup.tar.gz --strip 1"
```

---

## 🔧 Configurações Avançadas

### Aumentar réplicas (Alta disponibilidade):
```yaml
deploy:
  replicas: 3  # 3 instâncias rodando
```

**⚠️ ATENÇÃO**: SQLite não suporta múltiplas escritas simultâneas. Use apenas 1 réplica ou migre para PostgreSQL/MySQL para HA real.

### Limitar recursos por nó:
```yaml
deploy:
  placement:
    constraints:
      - node.role == worker
      - node.labels.type == api
```

### Adicionar secrets:
```bash
echo "minha-chave-secreta" | docker secret create api_key -
```

```yaml
secrets:
  - api_key

services:
  fingerprint-api:
    secrets:
      - api_key
    environment:
      - API_KEY_FILE=/run/secrets/api_key
```

---

## 📞 Suporte

- **GitHub**: https://github.com/jonemp31/whats-fingerprint-api
- **Docker Hub**: https://hub.docker.com/r/jondevsouza31/whats-fingerprint-api
- **Issues**: Abra uma issue no GitHub para reportar bugs

---

## 🎯 Checklist Pós-Deploy

- [ ] Serviço está rodando: `docker service ls`
- [ ] Health check está OK: `curl http://localhost:3000/health`
- [ ] Dashboard acessível: `http://localhost:3000`
- [ ] Pool está funcionando: `curl http://localhost:3000/api/v1/fingerprint/auto`
- [ ] Volume persistente criado: `docker volume ls`
- [ ] Logs sem erros: `docker service logs fingerprint-api_fingerprint-api`

---

🚀 **Deploy concluído com sucesso!** A API está pronta para produção.
