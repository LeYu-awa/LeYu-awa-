import requests
import json

def test_login():
    url = "http://localhost:8080/api/login"
    
    # Test case 1: Successful login
    payload_success = {
        "username": "admin",
        "password": "123456"
    }
    
    try:
        print("Testing successful login...")
        response = requests.post(url, json=payload_success)
        print(f"Status Code: {response.status_code}")
        print(f"Response: {response.text}")
        
        if response.status_code == 200 and "token" in response.text:
            print("✅ Success: Login successful as expected")
        else:
            print("❌ Failure: Login failed unexpectedly")
            
    except Exception as e:
        print(f"❌ Error: {str(e)}")

    print("\n" + "="*30 + "\n")

    # Test case 2: Failed login (wrong password)
    payload_fail = {
        "username": "admin",
        "password": "wrongpassword"
    }
    
    try:
        print("Testing failed login (wrong password)...")
        response = requests.post(url, json=payload_fail)
        print(f"Status Code: {response.status_code}")
        print(f"Response: {response.text}")
        
        if response.status_code != 200:
            print("✅ Success: Login failed as expected")
        else:
            print("❌ Failure: Login succeeded unexpectedly")
            
    except Exception as e:
        print(f"❌ Error: {str(e)}")

if __name__ == "__main__":
    test_login()
