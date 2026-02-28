# 🌤️ ZipWeather

ZipWeather é uma aplicação desenvolvida em **Go 1.23.6** que recebe um **CEP válido**, consulta o **ViaCEP** para identificar a cidade e, em seguida, consulta a API da **WeatherAPI** para retornar o clima atual da localidade.  

Este projeto foi desenvolvido como parte do desafio da **Pós Go Expert - Full Cycle**.

---

## 🚀 Como Funciona

Ao receber um CEP válido (8 dígitos), a aplicação realiza os seguintes passos:

1. Consulta o ViaCEP para obter os dados da cidade.
2. Extrai o nome da cidade.
3. Consulta a WeatherAPI utilizando o endpoint `https://api.weatherapi.com/v1/current.json`.
4. Retorna a temperatura atual da cidade em:
   - Celsius
   - Fahrenheit
   - Kelvin

---

## 📡 Endpoint

```
GET /ceps/{cep}
```

### Exemplo de Requisição

```
GET /ceps/06210050
```

### Exemplo de Resposta

```json
{
  "Celsius": 22.2,
  "Fahrenheit": 72,
  "Kelvin": 295.35
}
```

---

## 🧰 Tecnologias Utilizadas

- Go 1.23.6
- Docker
- ViaCEP API
- WeatherAPI
- Google Cloud Run

---

## 🐳 Executando Localmente com Docker

### Build da imagem

```bash
docker build -t zipweather .
```

### Rodar o container

```bash
docker run --rm -p 8080:8080 zipweather
```

A aplicação ficará disponível em:

```
http://localhost:8080/ceps/06210050
```

---

## ☁️ Testando no Google Cloud Run

A aplicação está publicada no Cloud Run.

Exemplo de requisição:

```
https://zipweather-j32hhe7qia-uc.a.run.app/ceps/06210050
```

Basta substituir o CEP pelo desejado.

---

## 🎯 Objetivo do Projeto

- Praticar consumo de APIs externas em Go
- Aplicar boas práticas da linguagem
- Trabalhar com containerização via Docker
- Realizar deploy no Google Cloud Run
- Consolidar os conceitos aprendidos na Pós Go Expert

---

## 👨‍💻 Autor

Guilherme Ayusso