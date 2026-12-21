package integration

import (
	"testing"
)

func runTestServer() { //*httptest.Server {
	// TODO fix tests
	//return httptest.NewServer(config.SetupServer())
}

func TestIntegrationGetQuestsHandler(t *testing.T) {
	// TODO fix tests
	//testServer := runTestServer()
	//defer testServer.Close()
	//
	//resp, err := http.Get(fmt.Sprintf("%s/quests", testServer.URL))
	//
	//if err != nil {
	//	t.Fatalf("Expected no error, got %v", err)
	//}
	//
	//if resp.StatusCode != 200 {
	//	t.Errorf("expected 200 got: %v", resp.StatusCode)
	//}
}

// TODO add more complete tests

// TODO test delete quest deletes all entries and images
// TODO test fetching quest with unknown status or type (page of quests returns the page without the quest, single one returns 500)
// TODO test to get quests with and without images (in page or by itself)
// TODO tests for fields full of whitespaces (create quest and create entry)
