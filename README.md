# Roleta da daily

Sorteia quem apresenta a daily. Uma roleta gira na tela; você gira com o mouse ou clica em **Sortear**, e a roleta para em uma pessoa.

O vencedor é decidido pelo servidor, não pelo gesto: ninguém consegue "mirar" na roleta.

![Roleta da daily](docs/screenshot.png)

## Como usar

```sh
git clone https://github.com/octaviobarbosa/daily-randomizer.git
cd daily-randomizer
make run
```

Veja os [requisitos](#requisitos) antes de rodar.

O servidor abre a roleta (<http://127.0.0.1:3030>) numa janela própria assim que sobe: Chrome, Chromium, Brave ou Edge em modo app, sem abas nem barra de endereço. Sem nenhum deles, abre o navegador padrão com `xdg-open`; sem tela, só avisa no log.

- **`/`** – a roleta e os 10 últimos sorteados.
- **`/pessoas`** – cadastrar, ativar, desativar e remover pessoas.

São necessárias pelo menos 2 pessoas ativas para sortear.

### Abrindo o binário

Depois de `make build`, o `bin/daily-randomizer` também abre com duplo clique. Aparece só a janela da roleta, sem terminal, e **fechar a janela encerra o servidor**.

- A janela usa um perfil próprio do navegador, em `~/.config/daily-randomizer/perfil`. Mudo, volume e som do sorteio ficam salvos nele, separados do seu navegador de uso normal.
- Sem terminal, um erro (por exemplo, a porta já em uso) aparece como aviso na tela (`notify-send`) e fica em `~/.config/daily-randomizer/daily-randomizer.log`, que guarda só a última execução.
- Sem Chrome, Chromium, Brave nem Edge, ele abre um terminal com o servidor dentro e a roleta no navegador padrão (`xdg-open`). Esse terminal fica aberto até você apertar Enter, e fechá-lo encerra o servidor.
- Rodando de um terminal (`make run`, `make start`), ele não abre outro terminal: abre a janela da roleta, e `Ctrl+C` ou fechar a janela encerra o servidor.

Funciona no Linux, testado com o Chrome. O terminal de reserva pode ser `gnome-terminal`, `x-terminal-emulator`, `konsole`, `xfce4-terminal` ou `xterm`.

### Sorteando

- Arraste a roleta e solte com velocidade, ou clique em **Sortear**.
- Gestos muito lentos ou muito curtos não contam, e o centro da roleta não aceita arraste.
- A cada pino que passa pela seta, toca um "tic" curto, no arrasto e no giro (a roleta parada, girando devagar sozinha, fica em silêncio). O som é gerado no navegador, sem arquivo de áudio, e começa depois do primeiro clique ou arrasto, porque os navegadores bloqueiam som antes disso.
- Abaixo do **Sortear** ficam o botão de mudo (🔊/🔇) e o controle de volume. Mexer no volume a partir de zero tira do mudo, e o botão em silêncio sempre volta a tocar. A escolha fica salva no navegador.
- Ao parar, um painel mostra o sorteado com confete e toca o **som do sorteio**. O som do giro (os tics) é sempre o mesmo; só o do sorteio muda.
- Para trocar o som do sorteio, abra **Personalizar sons** abaixo do **Sortear**: escolha um som pronto (Fanfarra, Sino ou Tcharam), um dos seus ou **Nenhum**, e use **Testar** para ouvir. A escolha fica salva no navegador.
- Para ter mais sons, use **Enviar som** na mesma tela (mp3, wav ou ogg, até 5 MB). O arquivo fica na pasta `sons`, ao lado do programa, e aparece na lista em **Seus sons**. Também dá para copiar arquivos direto para essa pasta. Para apagar um som, apague o arquivo da pasta.
- Feche o painel de parabéns com **Fechar** ou `Esc`.
- Só um giro por vez, e há **10 s de intervalo** depois que o giro termina: o botão e o arrasto ficam desligados com o aviso "Próximo sorteio em N s". Quem manda é o servidor, então recarregar a página não burla o intervalo (a tela só descobre quanto falta ao tentar sortear).

### Modos de giro

A cada giro, o servidor sorteia um de 4 modos, com a mesma chance para cada um. O modo muda só a animação, nunca a chance de alguém ganhar.

- **Normal** – perde velocidade devagar até parar.
- **Turbo** – acelera por 5 s até soltar fumaça e freia de uma vez, com som de derrapagem. Quem pede menos movimento no sistema não vê a fumaça.
- **Segundo giro** – quase para em um nome, gira de novo e para em outro.
- **Volta** – passa do sorteado, quase para no nome seguinte e volta um nome.

### Pessoas

- **Desativar** tira a pessoa da roleta, mas ela continua na lista.
- **Remover** some das listas, mas o histórico mantém o nome. Depois de removido, o nome pode ser cadastrado de novo.
- Nomes têm de 1 a 50 caracteres e não podem se repetir entre pessoas não removidas.

## Requisitos

- Go 1.26 ou mais novo (o servidor usa só a biblioteca padrão e o SQLite em Go puro, sem CGO).
- Node.js, apenas para rodar os testes da tela.
- `make`.
- Linux, com Chrome, Chromium, Brave ou Edge, só para abrir a janela sozinho. Sem eles, `xdg-open` e um dos terminais citados acima fazem o papel. Sem nada disso o servidor sobe do mesmo jeito (testado só no Linux); é só abrir o endereço à mão.

## Comandos

`make` sem argumentos lista tudo.

| Comando | O que faz |
| --- | --- |
| `make run` | Roda o servidor e abre a janela. |
| `make build` | Gera `bin/daily-randomizer`. |
| `make start` | Compila e roda o binário (também abre a janela). |
| `make test` | Todos os testes (Go e Node). |
| `make test-go` | Só os testes do servidor, com `-race`. |
| `make test-js` | Só os testes da lógica da tela. |
| `make vet` | Análise estática do Go. |
| `make fmt` | Formata o código Go. |
| `make fmt-check` | Falha se algum arquivo Go não estiver formatado. |
| `make check` | Formatação, análise e testes. |
| `make clean` | Apaga só o binário. O banco e os sons não são tocados. |

Porta, banco e pasta de sons podem ser trocados:

```sh
make run ADDR=127.0.0.1:8080 DB=/caminho/outro.db SOUNDS=/caminho/sons
```

O servidor também aceita as flags `-addr` (padrão `127.0.0.1:3030`), `-db` (padrão `daily.db`) e `-sounds` (padrão: pasta `sons` ao lado do binário; com `make`, `bin/sons`). Ele escuta só em `127.0.0.1` por padrão; não há login.

## Dados

Pessoas e sorteios ficam em um arquivo SQLite (`daily.db`, criado na pasta onde o servidor roda). Para guardar ou mover os dados, copie esse arquivo. Bancos criados antes do botão de remover são atualizados sozinhos na primeira partida.

Os sons enviados ficam na pasta `sons`, ao lado do binário (a pasta é criada no primeiro envio). Para levar seus sons para outra máquina, copie essa pasta.

## Como o sorteio funciona

1. O navegador envia a velocidade de soltura, o ângulo em que a roleta estava e a lista de pessoas que ele está vendo.
2. O servidor soma à rotação do gesto (`velocidade² / 600`) um valor secreto sorteado entre 0° e 360° (fonte criptográfica, nunca enviado ao navegador). Esse valor torna o ponto de parada imprevisível. Por isso nada que o navegador envia (velocidade, ângulo ou gesto) muda a chance de alguém ganhar, e quem aciona o sorteio não escolhe o vencedor. O ângulo tem de estar entre 0° e 360° (fora disso, `400 INVALID_ANGLE`), e a conta o reduz a uma volta antes de somar. O intervalo de 10 s entre sorteios dificulta repetir até sair o nome desejado, mas não impede; todos os sorteios ficam no histórico.
3. O vencedor é o setor que fica sob a seta no ângulo final. O servidor grava o sorteio e devolve o modo, a rotação total e a duração do giro.
4. O modo é sorteado à parte (fonte criptográfica) e define o caminho até o ponto de parada:

   | `spinMode` | Rotação total | Duração |
   | --- | --- | --- |
   | `normal` | a do passo 2 | `3 × rotação / velocidade` |
   | `turbo` | a do passo 2 mais voltas inteiras | 5 s acelerando e 0,8 s freando |
   | `respin` | a do passo 2 mais 540° | a do normal mais 3,5 s |
   | `reverse` | a do passo 2 | `3 × (rotação + um setor) / velocidade` mais 1,5 s |

5. O navegador só anima: a roleta parte da velocidade do gesto e segue o caminho do modo. A seta se dobra contra cada pino que se aproxima e é solta quando ele passa.

Se a lista de pessoas mudou entre o clique e a resposta, o servidor recusa (`409 PARTICIPANTS_CHANGED`) e a tela pede para girar de novo.

## API

Respostas de erro têm o formato `{"error": "CODIGO"}`.

| Rota | O que faz |
| --- | --- |
| `GET /api/people` | Lista as pessoas (não removidas). |
| `POST /api/people` | Cadastra: `{"name": "Ana"}`. Erros: `INVALID_NAME`, `NAME_TAKEN`. |
| `PATCH /api/people/{id}` | Ativa ou desativa: `{"active": false}`. |
| `DELETE /api/people/{id}` | Remove (some das listas, histórico mantido). |
| `GET /api/draws?limit=10` | Últimos sorteios, do mais novo para o mais antigo. |
| `POST /api/draws` | Sorteia: `{"releaseVelocity", "restAngle", "participantIds"}`. O campo opcional `spinMode` escolhe o modo de giro; sem ele, o modo é sorteado. Erros: `INVALID_VELOCITY`, `INVALID_ANGLE`, `INVALID_MODE`, `PARTICIPANTS_CHANGED`, `NOT_ENOUGH_PEOPLE`, `SPIN_IN_PROGRESS` (409, giro em andamento) e `DRAW_COOLDOWN` (429, dentro dos 10 s depois do giro; traz `retryAfterMs` e o cabeçalho `Retry-After`). |
| `GET /api/sounds` | Lista os sons da pasta `sons`: `[{"file": "palmas.mp3", "name": "palmas"}]`. |
| `POST /api/sounds` | Envia um som (formulário com o campo `file`: mp3, wav ou ogg, até 5 MB). Erros: `INVALID_NAME`, `INVALID_SOUND`, `SOUND_TOO_LARGE`, `NAME_TAKEN`. |
| `GET /api/sounds/{file}` | Devolve o arquivo de áudio. |

## Estrutura

```
main.go        entrada: flags, banco e servidor
api.go         rotas HTTP e páginas
browser.go     abre a janela de app (ou o navegador padrão), log em arquivo e avisos na tela
store.go       SQLite: pessoas, sorteios e migração
sounds.go      pasta de sons: listar, enviar e servir
physics.go     rotação, duração e vencedor do giro
terminal.go    abre um terminal quando o binário é aberto sem um
web/           tela (HTML, CSS e JS puro com canvas)
  logic.js     lógica da roleta, sem DOM (é o que os testes de Node cobrem)
  app.js       desenho no canvas e eventos do mouse
  smoke.js     fumaça do modo turbo (canvas)
  skid.mp3     derrapagem do modo turbo
  sound.js     o "tic" de cada pino, a derrapagem, o som do sorteio e o volume (Web Audio)
webtest/       testes da lógica da tela (Node)
*_test.go      testes do servidor
```

## Créditos

O som da derrapagem (`web/skid.mp3`) é um trecho de [Braking Car Sound Effect](https://www.youtube.com/watch?v=352TQrQTwyc), do canal Sound Effects & Templates, publicado como "No copyright. Free download and use".

## Licença

[MIT](LICENSE)
