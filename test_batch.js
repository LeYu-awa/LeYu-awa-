const axios = require('axios');

axios.post('http://localhost:5173/api/employee/batch', {
  team_id: 1,
  names: ["123"]
}, {
  headers: {
    Authorization: 'Bearer ' // We don't have token, but wait, it will return 401 if unauthorized.
  }
}).catch(err => {
  console.log(err.response ? err.response.data : err.message);
});
