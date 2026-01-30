# https://www.zup.com.br/blog/testes-de-apis-rest-com-python-e-pytest-parte-2
# https://dadosaocubo.com/manipulando-dados-em-postgresql-com-python/#:~:text=Conex%C3%A3o%20do%20Python%20com%20o%20PostgreSQL&text=Para%20isso%2C%20utilizamos%20a%20fun%C3%A7%C3%A3o,a%20comunica%C3%A7%C3%A3o%20com%20o%20Postgres.&text=Chamamos%20a%20fun%C3%A7%C3%A3o%20que%20tem,conseguimos%20conectar%20Python%20com%20PostgreSQL.

# pytest testLogin.py -s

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


# Função para definição de veriáveis de api
def test_login():    
    url = "http://localhost:20100/login"
    data = {"userName": "qwe", "passWord": "76d80224611fc919a5d54f0ff9fba446" }  
    resposta = requests.post(url, json=data)
    resposta_dict = resposta.json()

    status = resposta_dict['auth']
   
    assert status == True

    token = resposta_dict['token']   
    

    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }
    
    # Teste na api GetAllUsers
    url = "http://localhost:20100/acl/user/v1/GetAllUsers"    
    resposta = requests.get(url, headers=headers)
    resposta_dict = resposta.json()    
    msg = resposta_dict['msg']
    
    assert msg == "ok"

    # Teste na api GetUserByID
    url = "http://localhost:20100/acl/user/v1/GetUserByID" 
    data = {"Userid": 1}
    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()    
    msg = resposta_dict['msg']
    if msg == "error":          
      print("Msg:", msg)
      err = resposta_dict['err']
      print("Valor de err:", err)

    assert msg == "ok"

    # Teste na api InsertUser      
    url = "http://localhost:20100/acl/user/v1/InsertUser" 
    data = {
            "Removido": True,    
            "Username": "user_" + datetime.now().isoformat(),    
            "Password": "76d80224611fc919a5d54f0ff9fba446",    
            "Datacadastro" : datetime.now().isoformat(),
            "Dataexpiracao": None,
            "Userbloqueado": False,
            "Trocarsenha": False  
    }
    
    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()    
    status = resposta_dict['status']
    if status == "error":          
      print("***data:", data)
      print("status:", status)
      msg = resposta_dict['msg']
      print("Valor de msg:", msg)

    assert status == "success"
    

    url = "http://localhost:20100/acl/user/v1/InsertUser" 
    data = {
            "Removido": True,    
            "Username": "user_" + datetime.now().isoformat(),    
            "Password": "76d80224611fc919a5d54f0ff9fba446",    
            "Datacadastro" : datetime.now().isoformat(),
            "Dataexpiracao": None,
            "Userbloqueado": "Flase",
            "Trocarsenha": False  
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()    
    status = resposta_dict['status']

    assert status == "error"


# Teste na api GetAllGroups
def test_GetAllGroups():  
    resposta_dict = makeLogin() # faz login para pegar token
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/group/v1/GetAllGroups" 
    
    data = {
    
    }

    resposta = requests.get(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    msg = resposta_dict['msg']
    assert msg == "ok"
    #print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))

 
# Teste na api GetGroupByID
def test_GetGroupByID(): 

   # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select max(groupid) from aclgroup")
    maxID = cursor.fetchone() 

    # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/group/v1/GetGroupByID" 
    
    data = {
      "Groupid":3
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    #print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))



# Teste na api InsertGroup
def test_InsertGroup():
   # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/group/v1/InsertGroup" 
    datahora = datetime.now().isoformat()    
    data = {
      "removido": False,
      "codigogroup": "codpy_" + datahora,
      "tipogroup": "g",
      "nomegroup": "nomepy_" + datahora
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    #print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))


# Teste na api UpdateGroup
def test_UpdateGroup():

    # Conecta com o banco dados
    cursor = conecta_db()    
    cursor.execute("select max(groupid) from aclgroup")
    maxID = cursor.fetchone()

    # faz login para pegar token
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/group/v1/UpdateGroup" 
    datahora = datetime.now().isoformat()
    print("*** Data e hora local:", datahora)
    data = {
      "groupid": int(maxID[0]),
      "removido": False,
      "codigogroup": "codpy_" + datahora,
      "tipogroup": "g",
      "nomegroup": "nomepy_" + datahora
    }

    resposta = requests.put(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    #print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))



# Teste na api DeleteUser
def test_DeleteGroup():  
    
    # Faz o login
    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    # Cria um registro para apagá-lo
    url = "http://localhost:20100/acl/group/v1/InsertGroup" 
    datahora = datetime.now().isoformat()    
    data = {
      "removido": False,
      "codigogroup": "codpy_" + datahora,
      "tipogroup": "g",
      "nomegroup": "nomepy_" + datahora
    }
    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    
    # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select max(groupid) from aclgroup")

    maxID = cursor.fetchone()
    # print("[testUser.py|test_UpdateUser]Valor de ID:", int(maxID[0]))


    url = "http://localhost:20100/acl/group/v1/DeleteGroup" 
    momento = datetime.now().isoformat()
    data = {
            "groupid": int(maxID[0]),           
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
    print("[testUser.py|test_DeleteUser] ID deletado número:", int(maxID[0]))

