# https://www.zup.com.br/blog/testes-de-apis-rest-com-python-e-pytest-parte-2
# https://dadosaocubo.com/manipulando-dados-em-postgresql-com-python/#:~:text=Conex%C3%A3o%20do%20Python%20com%20o%20PostgreSQL&text=Para%20isso%2C%20utilizamos%20a%20fun%C3%A7%C3%A3o,a%20comunica%C3%A7%C3%A3o%20com%20o%20Postgres.&text=Chamamos%20a%20fun%C3%A7%C3%A3o%20que%20tem,conseguimos%20conectar%20Python%20com%20PostgreSQL.

# pytest testBairro.py -s

import pytest
import requests
import json
from datetime import datetime
import psycopg2

# Função para criar conexão no banco
def conecta_db():
  conn = psycopg2.connect(host='172.17.0.1', 
                         database='vdadosdev',
                         user='vdadmin',                          
                         password='p0stdb@!')
  cursor = conn.cursor()
  return cursor

# Faz login e seta as variáveis token e headers
def makeLogin():
    url = "http://localhost:20100/login"
    data = {"userName": "qwe", "passWord": "76d80224611fc919a5d54f0ff9fba446" }  
    resposta = requests.post(url, json=data)
    resposta_dict = resposta.json()

    return resposta_dict


# Teste na api GetAllGroups
def test_GetAllBairros():  
    resposta_dict = makeLogin() # faz login para pegar token
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/bairro/v1/GetAllBairros" 
    
    data = {
    
    }

    resposta = requests.get(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    msg = resposta_dict['msg']
    assert msg == "ok"
    #print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))

 
# Teste na api InsertGroup
def test_InsertBairro():
    # Conecta com o banco dados
    cursor = conecta_db()    
    cursor.execute("select max(bairroid) from vdabairro")
    maxID = cursor.fetchone()

   # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/bairro/v1/InsertBairro"
    datahora = datetime.now().isoformat() 
    
    if maxID[0]==None:
      numSequencial = "1"
    else:
      numSequencial = str(int(maxID[0])+1)
    
    data = {
      "removido": False,
      "Codigobairro": "codB_" + numSequencial,      
      "Nomebairro": "baipy_" + numSequencial
    }    

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()    
    # print("[testUser.py|test_InsertBairro] Valor retorno:", resposta)    
    status = resposta_dict['status']
    assert status == "success"
    

# Teste na api GetBairrosByID
def test_GetBairrosByID(): 

   # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select max(bairroid) from vdabairro")
    maxID = cursor.fetchone() 

    # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/bairro/v1/GetBairrosByID" 
    
    data = {
      "BairroID":int(maxID[0])
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()              
    status = resposta_dict['status']
    assert status == "success"
    # print("[testUser.py|test_GetBairrosByID]Valor resposta:", resposta_dict)
    


# Teste na api UpdateBairro
def test_UpdateBairro():

    # Conecta com o banco dados
    cursor = conecta_db()    
    cursor.execute("select max(bairroid) from vdabairro")
    maxID = cursor.fetchone()

    # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/bairro/v1/UpdateBairro" 
    datahora = datetime.now().isoformat()    
    if maxID[0]==None:
      numSequencial = 1
    else:
      numSequencial = int(maxID[0])
    
    data = {
       "BairroID":numSequencial,
      "removido": False,
      "Codigobairro": "codBMod_" + str(numSequencial),      
      "Nomebairro": "baipyMod_" + str(numSequencial)
    }    
        
    resposta = requests.put(url, json=data, headers=headers)
    resposta_dict = resposta.json()              
    status = resposta_dict['status']
    assert status == "success"
    #print("testBairro.py|test_UpdateBairro] ID alterado número:", int(maxID[0]))



# Teste na api DeleteBairro
def test_DeleteGroup():  
    # Recupera o maior ID para pode deletá-lo
    cursor = conecta_db()    
    cursor.execute("select max(bairroid) from vdabairro")

    maxID = cursor.fetchone()

    # Faz o login
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    # Cria um registro para apagá-lo
    url = "http://localhost:20100/acl/bairro/v1/InsertBairro" 
    datahora = datetime.now().isoformat()    
    if maxID[0]==None:
      numSequencial = "1"
    else:
      numSequencial = str(int(maxID[0])+1)
    
    data = {
      "removido": False,
      "Codigobairro": "codB_" + numSequencial,      
      "Nomebairro": "baipy_" + numSequencial
    }  

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    
    
    # print("[testUser.py|test_UpdateUser]Valor de ID:", int(maxID[0]))


    url = "http://localhost:20100/acl/bairro/v1/DeleteBairro" 
    momento = datetime.now().isoformat()
    data = {
            "bairroid": int(maxID[0]),           
    }

    resposta = requests.delete(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']

    if status == "error":          
      print("***data:", data)
      print("status:", status)
      msg = resposta_dict['msg']
      print("Valor de msg:", msg)

    assert status == "success"
    # print("[testUser.py|test_DeleteUser] ID deletado número:", int(maxID[0]))

