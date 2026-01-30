# https://www.zup.com.br/blog/testes-de-apis-rest-com-python-e-pytest-parte-2

# pytest testLogin.py -s

import pytest
import requests


def test_login(): 
    data = {"userName": "qwe", "passWord": "76d80224611fc919a5d54f0ff9fba446" }  
    url = "http://localhost:20100/login"
    resposta = requests.post(url, json=data)
    resposta_dict = resposta.json()

    status = resposta_dict['auth']
    print("Token:" + resposta_dict['token'])
    assert status == True
    

