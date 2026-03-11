async function testLogin() {
    const url = 'http://localhost:8080/api/login';
    
    // 测试用例1：成功登录
    const payloadSuccess = {
        username: 'admin',
        password: '123456'
    };

    console.log('Testing successful login...');
    try {
        const response = await fetch(url, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(payloadSuccess)
        });

        console.log(`Status Code: ${response.status}`);
        const data = await response.text();
        console.log(`Response: ${data}`);

        if (response.status === 200 && data.includes('token')) {
            console.log('✅ Success: Login successful as expected');
        } else {
            console.log('❌ Failure: Login failed unexpectedly');
        }
    } catch (error) {
        console.error(`❌ Error: ${error.message}`);
    }

    console.log('\n' + '='.repeat(30) + '\n');

    // 测试用例2：失败登录（错误密码）
    const payloadFail = {
        username: 'admin',
        password: 'wrongpassword'
    };

    console.log('Testing failed login (wrong password)...');
    try {
        const response = await fetch(url, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(payloadFail)
        });

        console.log(`Status Code: ${response.status}`);
        const data = await response.text();
        console.log(`Response: ${data}`);

        if (response.status !== 200) {
            console.log('✅ Success: Login failed as expected');
        } else {
            console.log('❌ Failure: Login succeeded unexpectedly');
        }
    } catch (error) {
        console.error(`❌ Error: ${error.message}`);
    }
}

testLogin();