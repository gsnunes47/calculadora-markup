# Calculadora de Precificação

Aplicação desktop em Go e Wails v3.1.0, com HTML, CSS e JavaScript vanilla.
Interface local para informar custo unitário e quantidade, consultar o markup
automático ou editá-lo, e visualizar/copiar preços unitário e final.

## Usar a calculadora

- Informe o custo em reais (`10,50` ou `1.234,56`) e a quantidade inteira positiva.
- O cálculo acontece automaticamente, ou pelo botão Calcular preço / Enter.
- O markup é sugerido pela tabela. Para substituí-lo, edite o campo com um percentual
  inteiro não negativo, inclusive zero. A indicação muda para Manual.
- Alterar custo ou quantidade volta ao markup automático da tabela.
- Copiar transfere o valor formatado em reais para a área de transferência.
- Entradas inválidas limpam os resultados e impedem a cópia de valores antigos.

A edição manual aplica-se ao cálculo atual, sem alterar a tabela comercial.
O preço unitário é arredondado ao centavo (meio centavo para cima) antes do total.
Toda seleção de regras e todo cálculo comercial são feitos em Go.

## Executar no Debian

Ambiente de referência: Debian 13 amd64, Go 1.26.11, Wails CLI v3.1.0,
GTK4 e WebKitGTK 6.0, com sessão gráfica ativa e CGO habilitado.
O mínimo declarado pelo módulo é Go 1.26.0. Use `wails3 doctor` para verificar
os pré-requisitos nativos. A CLI deve estar no PATH (normalmente `~/go/bin`).

```sh
go run .
```

Alternativamente, `wails3 task run` executa o mesmo comando pelo `Taskfile.yml`.
Não há recarga automática nesta estrutura mínima: após editar, feche e reabra.
Não são necessários npm, Vite ou downloads de recursos para a interface.
As dependências Go precisam estar disponíveis no cache antes de compilar offline.

## Compilar e validar

```sh
wails3 task build
./bin/calculadora-markup
go test ./...
go vet ./...
```

## Publicar no GitHub Pages

A versão web usa o mesmo domínio Go compilado para WebAssembly. O workflow em
`.github/workflows/pages.yml` recompila `web/main.go` e publica `dist/` a cada
push na branch `main`. Para gerar localmente:

```sh
bash scripts/build-pages.sh
```

No repositório do GitHub, habilite Pages com a fonte `GitHub Actions` uma vez.
O aplicativo desktop continua usando Wails; o Pages não executa Wails nem
precisa de servidor.

O build atual é local para desenvolvimento; empacotamento e distribuição Windows
serão tratados em outra etapa. Os arquivos HTML/CSS/JS são incorporados ao binário
pelo pacote `embed`, sem depender do diretório de frontend na execução.
As bibliotecas nativas do sistema continuam sendo necessárias.

## Estrutura atual

- `main.go`: cria a aplicação, disponibiliza os assets e abre a janela Wails.
- `app.go`: serviço registrado no Wails; converte entradas, chama o domínio e
  prepara o resultado para JavaScript.
- `app_test.go`: testes da camada de aplicação e do contrato JSON.
- `frontend/`: formulário, resultados, validação de formato e formatação pt-BR.
- `frontend/src/format.js`: conversão exata entre reais e centavos com `BigInt`;
  não calcula preços de venda.
- `frontend/tests/format.test.js`: casos de conversão e formatação; podem ser
  executados com `gjs -m frontend/tests/format.test.js` se GJS estiver disponível.
  GJS não é requisito para executar ou compilar a aplicação.
- `frontend/bindings/`: JavaScript gerado pelo Wails; não editar manualmente.
- `web/main.go`: adaptador WebAssembly usado pela versão do GitHub Pages.
- `scripts/build-pages.sh`: compila o WASM e monta os arquivos estáticos.
- `internal/pricing/`: domínio e testes, independentes do Wails.
- `Taskfile.yml`: comandos mínimos de execução, build local do Wails v3 e Pages.
- `go.mod` e `go.sum`: módulo original e dependências Go com versões/checksums.
- `AGENTS.md`: arquitetura, regras comerciais e fluxo incremental do projeto.

O Wails gerencia a janela, a WebView e o carregamento dos assets. Não há servidor
HTTP próprio ou API REST. O serviço `App` é registrado com `application.NewService`.
Wails v3 não utiliza o `wails.json` nem o diretório `wailsjs` do v2.

## Contrato dos bindings

`App.Calculate(cost, quantity)` recebe duas strings de inteiros decimais:
custo em centavos e quantidade em unidades. Retorna preços em centavos como strings
e `markup` também como string de inteiro. Isso preserva a precisão dos valores `int64`,
inclusive acima do limite seguro de `Number` do JavaScript.
Não enviar moeda formatada (`"10,00"`), valores fracionários ou reais no argumento
`cost`; `"1000"` representa R$ 10,00. Entradas não positivas, formatos inválidos
ou overflow produzem erro; o Wails rejeita a Promise, permitindo `try/catch`.

Exemplo para a futura interface (executado dentro da WebView):

```js
import { Calculate } from "/bindings/calculadora/app.js";

const result = await Calculate("1000", "300");
// { unitPrice: "1900", totalPrice: "570000", markup: "90" }
```

`App.CalculateWithMarkup(cost, quantity, markup)` recebe o terceiro argumento
também como string: `CalculateWithMarkup("1000", "300", "25")` retorna
`{ unitPrice: "1250", totalPrice: "375000", markup: "25" }`.
O contrato de `markup`, antes numérico, passou a string para manter exatos os
percentuais manuais grandes. Não converter valores financeiros para `Number`.

Para regenerar após mudar métodos ou modelos expostos:

```sh
wails3 task bindings
```

As tarefas `run` e `build` regeneram os bindings antes de executar. `go run .`
usa os arquivos gerados já presentes. O gerador usa `-b` para importar o runtime
local `/wails/runtime.js`; `BundledAssetFileServer` o disponibiliza sem npm/CDN.
