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

- Backend e domínio em Go; módulo existente `calculadora`, `go 1.24.4`.
- Integração desktop via Wails e WebView nativa.
- Frontend em HTML, CSS e JavaScript vanilla, sem frameworks ou CDNs.
- Desenvolvimento em Debian Linux; distribuição principal Windows x64.
- Preferir biblioteca padrão; Wails e suas dependências são exceções necessárias
  na camada desktop. O domínio continua usando somente a biblioteca padrão.
- Não usar Electron, banco de dados, autenticação ou histórico neste escopo.
- Não criar API REST nem servidor HTTP próprio para comunicação com a interface.
  Usar os bindings do Wails. Infraestrutura interna do Wails não é uma API própria.

A versão do Wails ainda precisa ser aprovada e fixada antes da instalação.
A estrutura com `wails.json` e `frontend/wailsjs` é referência do Wails v2.
Não misturar convenções ou comandos de v2 e v3.

Consulta oficial em 04/12/2026: o `go.mod` do Wails v2.17.0 declara Go 1.25.0;
a instalação atual do Wails v3 pede Go 1.26+. Portanto, não instalar `@latest`
presumindo compatibilidade com o Go 1.24.4 deste repositório. Na etapa de ambiente,
aprovar a versão do Wails e eventual atualização de Go, ou avaliar uma versão
anterior compatível, incluindo manutenção e correções disponíveis. Preservar o
`go.mod` até autorização explícita para essa preparação.

## Arquitetura e direção das dependências

Fluxo: frontend → bindings Wails → aplicação (`app.go`) → `internal/pricing`.

- `internal/pricing`: regras, seleção de markup, cálculo, validações e overflow.
  Não importar Wails, HTTP ou outras tecnologias de apresentação.
- `app.go`: futura camada de aplicação; expor operações pelos bindings e delegar
  cálculos ao domínio. Não duplicar a tabela de regras.
- `main.go`: futura inicialização da janela, configuração Wails, incorporação de
  recursos e registro dos bindings.
- `frontend/index.html`, `frontend/src/main.js`, `frontend/src/style.css`:
  apresentação, entrada, formatação pt-BR e chamadas aos bindings.
- `frontend/wailsjs`: bindings gerados no caso de adoção do Wails v2; não editar
  manualmente arquivos gerados. Adaptar o destino se outra versão for aprovada.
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
| 1–199 | 0 | 0 | 0 | 0 | 0 | 0 |
| 200–499 | 0 | 0 | 150 | 150 | 120 | 100 |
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
- Exportar somente a API necessária: atualmente `Markup`, `Calculate` e `Result`.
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

Estado inspecionado: Debian 13, Go 1.24.4, GCC e pkg-config disponíveis; CLI `wails`,
Node e npm não encontrados no PATH. GTK3 e WebKit2GTK 4.1 não foram localizados
pelo pkg-config. Isso não afeta os testes atuais do domínio.

Para o caminho Wails v2, preparar futuramente toolchain Go compatível com a versão
fixada, CLI correspondente, ferramentas C (`build-essential`), `pkg-config`,
`libgtk-3-dev` e `libwebkit2gtk-4.1-dev`. Usar a tag `webkit2_41` nesse caminho.
É necessária sessão gráfica para testar a janela no Debian. Validar com
`wails doctor` após instalação autorizada; a lista final depende da versão escolhida.

A documentação padrão do v2 lista Node/npm, e templates podem incluir ferramentas
de build JavaScript. A restrição original de não usar Node/npm continua sendo a
direção: avaliar assets estáticos e comandos de frontend sem npm na configuração
Wails, em vez de adotar o template vanilla sem revisão. Não afirmar que esse fluxo
foi validado antes de testá-lo. Qualquer relaxamento da restrição exige aprovação.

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
até 9007199254740991. Antes dos bindings, definir transporte exato (por exemplo,
strings decimais na aplicação) ou limites seguros explicitamente aprovados.
Evitar conversão silenciosa de valores grandes e preservar a capacidade do domínio.
Essa decisão ainda não é uma implementação nem uma nova regra comercial.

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
6. Documentação arquitetural — esta entrega, aguardando revisão.
7. Preparação Wails — próxima etapa, depende de aprovação; decidir versão, Go e
   viabilidade do frontend sem Node/npm antes de instalar.
8. Estrutura desktop — inicialização e assets incorporados conforme versão aprovada.
9. Bindings — aplicação delegando ao domínio e contrato com precisão monetária.
10. Interface — formulário simples, validação, Enter e cópia dos resultados.
11. Integração frontend/backend — exclusivamente pelos bindings.
12. Validação funcional — offline, responsividade e homologação comercial.
13. Build e distribuição Windows x64 — validar WebView2 e instalação offline.
14. Documentação final — README com execução, arquitetura, regras e build reproduzível.

Qualidade: domínio preservado, testes e vet aprovados, cálculos exatos em centavos,
recursos locais incorporados, comunicação via bindings, sem serviços externos,
execução desktop validada no destino e documentação coerente com o build real.
A antiga entrega por navegador, `POST /api/calculate`, abertura de URL e testes HTTP
não fazem parte do planejamento atual. Hoje `go run .` ainda não inicia um app:
não há pacote `main`; a execução futura seguirá as ferramentas da versão Wails adotada.

## Referências oficiais consultadas

- [Wails v2: estrutura de projeto](https://v2.wails.io/docs/gettingstarted/firstproject/)
- [Wails v2: instalação e dependências](https://v2.wails.io/docs/gettingstarted/installation/)
- [Wails v2: comandos de frontend configuráveis](https://v2.wails.io/docs/reference/project-config/)
- [Wails v2.17.0: requisito real de Go](https://raw.githubusercontent.com/wailsapp/wails/v2.17.0/v2/go.mod)
- [Wails v3: instalação](https://wails.io/quick-start/installation/)
- [Wails v3: build entre plataformas](https://wails.io/guides/build/cross-platform/)

Revalidar requisitos ao selecionar a versão; não aplicar instruções de v3 a v2.
