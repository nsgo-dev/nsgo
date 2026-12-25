---
title: Fazer uma mudança
description: "O que um pull request para o NSGo precisa: todos os backends, testes, documentação e uma linha de changelog."
group: Contribuir
order: 112
---

## Antes de começar

Abra uma issue ou discussão para qualquer coisa maior que uma correção, para combinar o design antes. Perguntas em aberto são decididas em [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Todos os backends

Uma mudança em um backend costuma valer para os outros. Faça-a em todos os alvos, ou abra uma [issue](https://github.com/nsgo-dev/nsgo/issues/new) para a lacuna, com o rótulo da sua plataforma.

## Verificações

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Adicione um teste para o que você muda e execute a [galeria](../contributing.md#a-galeria) nas plataformas que tocou. Formate com `gofmt`; a CI falha com arquivos não formatados.

## O pull request

1. Dê a ele um título no formato Conventional Commit, como `fix(linux): keep the caret after a paste`; ele vira o commit de squash.
2. Preencha o modelo: alvos tocados, capturas de antes e depois, verificações executadas.
3. Preencha o bloco `Local CI`: o commit enviado, sua base em `main`, cada comando com seu código de saída como `→ N`, o resultado e o que uma execução local não cobre.

Um bot rotula o pull request como `local-ci-pass`, `local-ci-fail` ou `local-ci-skipped` a partir desse bloco. As verificações obrigatórias continuam decidindo o merge.

Um `fix` que muda código sem mudar um teste (um arquivo `_test.go`, uma fixture em `testdata` ou `internal/moduletest`) recebe o rótulo `needs-regression-test` até adicionar um, ou até a descrição ter uma linha começando com `No test:` que diga por quê, como um bug que só um dispositivo real, um método de entrada ou a perda do dispositivo GPU mostram. O rótulo nunca bloqueia o merge.

## Documentação e changelog

- Atualize o documento cujos fatos mudam: `docs/architecture/` para como o NSGo funciona, `docs/public/` para como os apps o usam ([Documentação e site](docs.md)).
- Mantenha `README.md` e `docs/readme/README.zh-CN.md` equivalentes.
- Registre o que os usuários veem em uma linha, como `(#12 by @you)`, em um arquivo próprio em `changelog.d/` sob seu título, como `### Fixed` ([formato](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Coloque em `### Breaking` as mudanças que obrigam os apps a editar o código, dizendo como atualizar. Uma simples renomeação ou mudança de pacote mantém o nome antigo por uma versão menor, como declaração de encaminhamento marcada com `//go:fix inline` e `Deprecated:`, listada em `### Deprecated` ([renomear e mover](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/api-stability.md#renames-and-moves)).
