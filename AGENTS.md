# Calculadora de Precificação

## Contexto e objetivo

Aplicação desktop local para precificação comercial de produtos por custo unitário
e quantidade. Deve apresentar acréscimo, preço unitário e total em BRL, com entrada
e formatação pt-BR. O projeto também tem finalidade educacional: cada etapa deve
ser explicada, revisada e aprovada pelo desenvolvedor responsável.

Os cálculos devem funcionar offline, sem serviços externos. Recursos de interface
devem ser locais e incorporados ao executável. Preparação do ambiente e obtenção
das dependências de build são diferentes da execução offline do produto.

## Stack e decisões de versão

- Backend e domínio em Go; módulo preservado `calculadora`, mínimo Go 1.26.0,
  toolchain de referência Go 1.26.11.
- Integração desktop via Wails e WebView nativa.
- Frontend em HTML, CSS e JavaScript vanilla, sem frameworks ou CDNs.
- Desenvolvimento em Debian Linux; distribuição principal Windows x64.
- Preferir biblioteca padrão; Wails e suas dependências são exceções necessárias
  na camada desktop. O domínio continua usando somente a biblioteca padrão.
- Não usar Electron, banco de dados, autenticação ou histórico neste escopo.
- Não criar API REST nem servidor HTTP próprio para comunicação com a interface.
  Usar os bindings do Wails. Infraestrutura interna do Wails não é uma API própria.

Versão aprovada: Wails v3.1.0, fixada no módulo, com CLI correspondente.
O Go foi atualizado ao integrar essa dependência; o nome do módulo foi preservado.
Usar convenções v3: `application.New`, `app.Window.NewWithOptions` e Taskfile.
Não introduzir `wails.json`, `frontend/wailsjs` ou APIs do Wails v2.

## Arquitetura e direção das dependências

Fluxo: frontend → bindings Wails → aplicação (`app.go`) → `internal/pricing`.

- `internal/pricing`: regras, seleção de markup, cálculo, validações e overflow.
  Não importar Wails, HTTP ou outras tecnologias de apresentação.
- `app.go`: camada de aplicação; expor operações pelos bindings e delegar
  cálculos ao domínio. Não duplicar a tabela de regras.
- `main.go`: futura inicialização da janela, configuração Wails, incorporação de
  recursos e registro dos bindings.
- `frontend/index.html`, `frontend/src/main.js`, `frontend/src/style.css`:
  apresentação, entrada, formatação pt-BR e chamadas aos bindings.
- `App.Calculate`: serviço registrado via `application.NewService` no Wails v3.
  Bindings em `frontend/bindings`, gerados pela CLI com runtime local (`-b`).
  Não editar manualmente os arquivos gerados; usar `wails3 task bindings`.
- `Taskfile.yml`: comandos mínimos de build local e execução. Ainda sem hot reload,
  Vite ou tarefas de empacotamento; não copiar tarefas fora do escopo do projeto.
- `build`: recursos e configurações de distribuição; `scripts`: automação mínima.
- `README.md`: documentação final de execução, arquitetura e distribuição.

O domínio não depende das camadas externas. O frontend pode validar formato de
entrada e converter reais para centavos, mas não aplicar markup ou calcular preços.
Não introduzir interfaces, repositórios ou camadas sem necessidade concreta.

## Regras comerciais confirmadas no projeto

Fonte atual: `rules.go`, `calculator.go`, testes e decisões aprovadas na conversa.
As revisões abaixo substituem a tabela e a regra provisória da especificação inicial.

Percentuais de acréscimo sobre o custo (não são margem sobre o preço de venda):

| Custo unitário em centavos | 1–49 | 50–99 | 100–299 | 300–499 | 500–999 | ≥1000 |
|---|---:|---:|---:|---:|---:|---:|
| 1–200 | 0 | 0 | 0 | 0 | 0 | 0 |
| 201–499 | 0 | 0 | 150 | 150 | 120 | 100 |
| 500–999 | 0 | 150 | 100 | 90 | 80 | 75 |
| 1000–1499 | 0 | 100 | 100 | 90 | 80 | 75 |
| 1500–1999 | 0 | 100 | 90 | 85 | 75 | 70 |
| 2000–2999 | 0 | 100 | 90 | 80 | 70 | 65 |
| 3000–3999 | 0 | 100 | 80 | 80 | 70 | 65 |
| 4000–4999 | 0 | 100 | 75 | 75 | 70 | 65 |
| 5000–6999 | 0 | 100 | 75 | 70 | 65 | 60 |
| ≥7000 | 0 | 90 | 70 | 65 | 60 | 50 |

- Custo e quantidade devem ser positivos; quantidade é inteira.
- Custo, preços, quantidade e percentuais do domínio usam `int64`; moeda em centavos.
- Quantidades intermediárias usam o limite inferior aplicável. Abaixo de 50,
  acréscimo zero; a partir de 1000, última coluna.
- A partir de R$ 70, usar a última faixa, inclusive para custos acima de R$ 100.
- Acréscimo zero é válido: venda pelo custo.
- Preço unitário = custo × (100 + markup) / 100, arredondado ao centavo mais próximo;
  meio centavo arredonda para cima.
- Total = preço unitário já arredondado × quantidade.
- Verificar overflow antes de multiplicar ou somar; não usar `float64` para moeda.
- Entradas inválidas ou resultados fora de `int64` retornam erro e resultado vazio.
- Revisão autorizada: markup automático é editável na interface com um inteiro
  não negativo. `CalculateWithMarkup` aplica a escolha somente ao cálculo atual,
  preservando a tabela. Alterar custo/quantidade restaura a seleção automática.
  O botão "Usar automático" foi removido na simplificação da interface.
  O mesmo arredondamento e proteções valem no modo manual.

### Pontos ainda sujeitos à validação comercial

As regras acima estão aprovadas no contexto de desenvolvimento. Não presumir que
houve homologação externa pelo responsável comercial. Antes da entrega final,
confirmar com ele a venda pelo custo em 1–49 unidades e em toda a faixa até R$ 1,99,
além dos demais percentuais e do arredondamento. Não alterar regras aguardando
essa homologação. Limites comerciais de custo/quantidade, além dos limites técnicos
atuais, ainda não foram definidos; não inventar tetos.

Caso encontre inconsistência entre regras e testes, informar antes de modificar.

## Convenções Go e testes

- Usar nomes idiomáticos e comentários nas declarações exportadas.
- Exportar somente a API necessária: atualmente `Markup`, `Calculate`,
  `CalculateWithMarkup` e `Result` no domínio.
- Retornar erros compreensíveis; evitar `panic` em validações normais.
- Aplicar `gofmt` nos arquivos Go modificados, sem reformatação alheia ao escopo.
- Preservar testes existentes e exemplos usados no aprendizado.
- Usar `testing` da biblioteca padrão e table-driven tests com expectativas
  independentes da tabela de produção. `t.Run` identifica cada cenário.
- Testar faixas, transições, zero válido, entradas inválidas, arredondamento,
  overflow e valores grandes válidos. Cobertura não substitui qualidade dos casos.
- Executar `go test ./...` e `go vet ./...` quando aplicáveis.
  Para domínio isolado após integração desktop: `go test ./internal/pricing`.
- Integração Wails e testes visuais serão verificados nas etapas correspondentes,
  incluindo execução offline e validação real no Windows.

## Ambiente, build e distribuição planejados

Ambiente informado e validado pelo responsável com `wails3 doctor`: Debian 13 amd64,
CLI v3.1.0, Go 1.26.11, GTK4, WebKitGTK 6.0 e npm 10.9.9. A inspeção também
localizou GTK4/WebKitGTK 6.0 por pkg-config e a CLI em `~/go/bin/wails3`.
O Go padrão no PATH do executor ainda era 1.24.4; usar a toolchain 1.26.11
disponível, indicada no módulo. Não depender da versão inicial do PATH.

O build Linux usa CGO e os pacotes de desenvolvimento GTK4/WebKitGTK 6.0,
além de compilador C e pkg-config. É necessária sessão gráfica para abrir a janela.
Não usar as tags GTK3/WebKit2GTK 4.1 da alternativa Wails v2.

A estrutura mínima usa assets estáticos diretamente, sem npm, Vite ou bundler.
A disponibilidade de npm no ambiente não o torna necessário ao projeto.
Os assets são incorporados por `embed` e disponibilizados pelo Wails à WebView.
O arquivo `Taskfile.yml` local contém `bindings`, `run` e `build`; executar com
`wails3 task run` / `wails3 task build`, ou `go run .` para abrir a janela.
As tarefas `run` e `build` regeneram os bindings. `go run .` usa os arquivos presentes.
Mudanças exigem reiniciar a aplicação; recarga automática não faz parte desta etapa.

Windows x64 exige WebView2 Runtime no destino, além do executável. Planejar a
distribuição para máquinas offline com runtime já instalado ou instalador offline;
não depender de download durante uso ou instalação offline. Go, CLI e Node não são
requisitos de execução para o usuário final. NSIS só será necessário se for escolhido
um instalador nesse formato. Não prometer um único executável independente de
componentes nativos do sistema.

Na etapa de distribuição, validar a compilação Debian → Windows da versão escolhida
e testar em Windows real ou VM. Se necessário, usar build em Windows. Não reutilizar
automaticamente o antigo script `GOOS/CGO_ENABLED=0`: a WebView Linux tradicional
usa CGO e bibliotecas nativas. O antigo build universal sem CGO precisa ser revisto.

### Precisão na fronteira com JavaScript

O domínio aceita `int64`, mas `Number` do JavaScript só representa inteiros exatamente
até 9007199254740991. `App.Calculate` recebe custo em centavos e quantidade como
strings decimais; `CalculationResult` retorna `unitPrice` e `totalPrice` como strings
de centavos e `markup` como string de inteiro. `App.CalculateWithMarkup` recebe
o percentual manual também como string. Converter com `strconv.ParseInt` /
`FormatInt` na aplicação, sem `float64` ou restrição artificial do domínio.
Não converter preços grandes para `Number` no frontend. Testar também a serialização.

## Fluxo incremental obrigatório

1. Implementar somente a etapa explicitamente autorizada; não antecipar funcionalidades.
2. Inspecionar arquivos e preservar alterações do usuário.
3. Explicar decisões, código e conceitos Go novos de forma educativa.
4. Informar arquivos criados/modificados e validações com seus resultados reais.
5. Sugerir mensagem Conventional Commits.
6. Aguardar revisão e aprovação antes da próxima etapa.

Nunca executar `git add`, `git commit` ou `git push` automaticamente.
Não instalar ferramentas/dependências sem autorização. Evitar consumo desnecessário
de recursos. Não modificar regras comerciais como efeito da migração de arquitetura.

## Planejamento e critérios de conclusão

1. Módulo Go — concluído.
2. Regras comerciais — implementadas, com revisões descritas acima.
3. Testes das regras — implementados, incluindo `rules_table_test.go`.
4. Motor de cálculo — implementado e independente da apresentação.
5. Testes do motor — implementados.
6. Documentação arquitetural — criada e atualizada para Wails v3.
7. Preparação Wails — aprovada e concluída pelo responsável; Doctor com SUCCESS.
8. Estrutura desktop — janela básica e assets incorporados, entrega para revisão.
9. Bindings — serviço e JavaScript gerado implementados, aguardando revisão.
10. Interface — formulário com markup editável, validação, Enter e cópia; para revisão.
11. Integração desktop — implementada exclusivamente pelos bindings; integração
    web — implementada pelo adaptador WebAssembly; cálculos automático e manual
    validados nos dois alvos.
12. Validação funcional — offline, responsividade e homologação comercial.
13. Build e distribuição Windows x64 — validar WebView2 e instalação offline.
14. Documentação final — README com execução, arquitetura, regras e build reproduzível.

Qualidade: domínio preservado, testes e vet aprovados, cálculos exatos em centavos,
recursos locais incorporados, comunicação via bindings, sem serviços externos,
execução desktop validada no destino e documentação coerente com o build real.
A antiga entrega por navegador, `POST /api/calculate`, abertura de URL e testes HTTP
não fazem parte do planejamento atual. `go run .` inicia a calculadora desktop
com o domínio conectado ao frontend pelos bindings.

## Referências oficiais consultadas

- [Wails v3.1.0: exemplo de janela básica](https://github.com/wailsapp/wails/blob/v3.1.0/v3/examples/plain/main.go)
- [Wails v3.1.0: requisito de Go](https://github.com/wailsapp/wails/blob/v3.1.0/v3/go.mod)
- [Wails v3: instalação](https://wails.io/quick-start/installation/)
- [Wails v3: build entre plataformas](https://wails.io/guides/build/cross-platform/)

Revalidar requisitos ao atualizar a versão; não aplicar instruções de v2 a v3.
