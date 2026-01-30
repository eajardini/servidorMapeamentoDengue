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
            "Removido": False,    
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
            "Removido": False,    
            "Username": "user_" + datetime.now().isoformat(),    
            "Password": "76d80224611fc919a5d54f0ff9fba446",    
            "Datacadastro" : datetime.now().isoformat(),
            "Dataexpiracao": None,
            "Userbloqueado": "False",
            "Trocarsenha": False  
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()    
    status = resposta_dict['status']

    assert status == "error"


# Teste na api UpdateUser
def test_UpdateUser():  

    # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select max(userid) from acluser")

    maxID = cursor.fetchone()
    # print("[testUser.py|test_UpdateUser]Valor de ID:", int(maxID[0]))

    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/user/v1/UpdateUser" 
    momento = datetime.now().isoformat()
    data = {
            "userid": int(maxID[0]),
            "Removido": False,    
            "Username": "user_" + momento,    
            "Password": "76d80224611fc919a5d54f0ff9fba446",    
            "Datacadastro" : momento,
            "Dataexpiracao": momento,
            "Userbloqueado": False,
            "Trocarsenha": False  
    }

    resposta = requests.put(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']

    if status == "error":          
      print("***data:", data)
      print("status:", status)
      msg = resposta_dict['msg']
      print("Valor de msg:", msg)

    assert status == "success"
    print("[testUser.py|test_UpdateUser]ID alterado número:", int(maxID[0]))


def test_ChangeUserPassword():  
  # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select userid, username from acluser where userid = (select max(userid) from acluser)")

    maxID = cursor.fetchone()
    # print("***[testUser.py|test_UpdateUser]Valor de ID:", maxID)

    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/user/v1/ChangeUserPassword" 
    momento = datetime.now().isoformat()
    data = {
            "userid": int(maxID[0]), 
            "password": "202cb962ac59075b964b07152d234b70"          
    }

    resposta = requests.put(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']

    if status == "error":          
      print("***data:", data)
      print("status:", status)
      msg = resposta_dict['msg']
      print("Valor de msg:", msg)

    assert status == "success"

    #@ Realiza novo login para ver se deu certo a troca da senha
    url = "http://localhost:20100/login"
    data = {"userName": maxID[1], "passWord": "202cb962ac59075b964b07152d234b70" }  
    resposta = requests.post(url, json=data)
    resposta_dict = resposta.json()    
    status = resposta_dict['auth']
   
    assert status == True

    print("[testUser.py|test_UpdateUser] ID do password alterado:", int(maxID[0]))


 # Teste na api DeleteUser
def test_DeleteUser():  
  # Recupera o maior ID para pode alterá-lo
    cursor = conecta_db()    
    cursor.execute("select max(userid) from acluser")

    maxID = cursor.fetchone()
    # print("[testUser.py|test_UpdateUser]Valor de ID:", int(maxID[0]))

    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/user/v1/DeleteUser" 
    momento = datetime.now().isoformat()
    data = {
            "userid": int(maxID[0]),           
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

def test_InsertUserInGroup():  
    # Recupera o maior ID de usuário que não esteja removido
    cursor = conecta_db()    
    cursor.execute("select max(userid) from acluser where removido = false")
    maxIDUser = cursor.fetchone()
    print("***[testUser.py|test_InsertUserInGroup]Valor de ID:", maxIDUser)

    # Recupera 5 IDs de grupo para cadastrálos ao usuário
    cursor.execute("select groupid from aclgroup where removido = false limit 5")
    maxIDGroup = cursor.fetchall()    
    groupID = []
    for i in maxIDGroup:       
       groupID.append(i[0])    

    resposta_dict = makeLogin()
    token = resposta_dict['token']   
    headers = {
        'Authorization': 'Bearer {}'.format(token)
    }

    url = "http://localhost:20100/acl/user/v1/InsertUserInGroup"     
    data = {
            "Userid": maxIDUser[0],
            "Groupsid": groupID          
    }

    resposta = requests.post(url, json=data, headers=headers)
    resposta_dict = resposta.json()          
    status = resposta_dict['status']
    assert status == "success"
    