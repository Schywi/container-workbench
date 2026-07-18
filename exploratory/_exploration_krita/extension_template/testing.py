import unittest
import http.client
import json


class TestHttpServer(unittest.TestCase):
    """Test suite for the HTTP server."""

    host = "localhost"
    port = 5000

    @classmethod
    def setUpClass(cls):
        """Set up shared resources for all tests."""
        cls.conn = http.client.HTTPConnection(cls.host, cls.port)

    @classmethod
    def tearDownClass(cls):
        """Clean up shared resources after all tests."""
        cls.conn.close()

    def send_post_request(self, endpoint, data):
        """Helper method to send a POST request."""
        headers = {"Content-Type": "application/json"}
        json_data = json.dumps(data)
        self.conn.request("POST", endpoint, json_data, headers)
        response = self.conn.getresponse()
        return response.status, response.read().decode()

    def send_get_request(self, endpoint):
        """Helper method to send a GET request."""
        self.conn.request("GET", endpoint)
        response = self.conn.getresponse()
        return response.status, response.read().decode()

   # def test_post_color(self):
     #   """Test POST /color."""
        # WORKS
    #   status, response = self.send_post_request("/color", {"color": {"r": 0, "g": 255, "b": 0, "a": 1}})
    #   self.assertEqual(status, 200, f"Response: {response}")
    #    print(f"POST /color passed: {response}")

   # def test_post_toggle_pencil(self):
   #     """Test POST /toggle_pencil."""
   #     status, response = self.send_post_request("/toggle_pencil", {})
   #     self.assertEqual(status, 200, f"Response: {response}")
   #     print(f"POST /toggle_pencil passed: {response}")

    #def test_post_brush(self):
     #   """Test POST /brush."""
    #    status, response = self.send_post_request("/brush", {"preset": "b)_Basic-1"})
    #    self.assertEqual(status, 200, f"Response: {response}")
    #    print(f"POST /brush passed: {response}")

   # def test_get_root(self):
     #   """Test GET /."""
    #    status, response = self.send_get_request("/")
   #     self.assertEqual(status, 200, f"Response: {response}")
   #     print(f"GET / passed: {response}")

    def test_get_brush(self):
        """Test GET /brush."""
        status, response = self.send_get_request("/brush")
        self.assertEqual(status, 200, f"Response: {response}")
        print(f"GET /brush passed: {response}")

   # def test_get_unknown(self):
    #    """Test GET /unknown (404 expected)."""
    #    status, response = self.send_get_request("/unknown")
    #    self.assertEqual(status, 404, f"Response: {response}")
    #    print(f"GET /unknown passed: {response}")


if __name__ == "__main__":
    unittest.main()
