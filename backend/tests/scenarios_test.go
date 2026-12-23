package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"hoopagate/internal/jsonx"
)

type scenario struct {
	id     string
	title  string
	graph  string
	file   string
	cypher string
	params string
	rows   []string
}

var scenarios = []scenario{
	{
		id:    "TC-G1",
		title: "производные партии плавки П-1157",
		graph: "production",
		file:  "g1.json",
		cypher: `MATCH (n0:MaterialLot {num: $p1})-[e1:MATERIAL*2..4]->(n1:MaterialLot)
WITH n0, n1
ORDER BY n1.num ASC
LIMIT 1000
RETURN properties(n1) AS target`,
		params: `{"p1":"П-1157"}`,
		rows:   []string{"Р-60311", "Р-60312", "С-48213", "С-48214"},
	},
	{
		id:    "TC-G2",
		title: "исходные партии рулона Р-60312",
		graph: "production",
		file:  "g2.json",
		cypher: `MATCH (n0:MaterialLot {num: $p1})<-[e1:MATERIAL*2..4]-(n1:MaterialLot)
WITH n0, n1
ORDER BY n1.num ASC
LIMIT 1000
RETURN properties(n1) AS target`,
		params: `{"p1":"Р-60312"}`,
		rows:   []string{"П-1157", "С-48214"},
	},
	{
		id:    "TC-G3",
		title: "производные партии плавки П-1157 с путём",
		graph: "production",
		file:  "g3.json",
		cypher: `MATCH p1 = (n0:MaterialLot {num: $p1})-[e1:MATERIAL*2..4]->(n1:MaterialLot)
WITH n0, n1, nodes(p1) AS pn1, relationships(p1) AS pe1
ORDER BY n1.num ASC
LIMIT 1000
RETURN properties(n1) AS target, pn1 AS path_nodes_0, pe1 AS path_edges_0`,
		params: `{"p1":"П-1157"}`,
		rows:   []string{"Р-60311", "Р-60312", "С-48213", "С-48214"},
	},
	{
		id:    "TC-E1",
		title: "рабочие центры ККЦ",
		graph: "production",
		file:  "e1.json",
		cypher: `MATCH (n0:Equipment {name: $p1})-[e1:CONTAINS]->(n1:Equipment {level: $p2})
WITH n0, n1
ORDER BY n1.code ASC
LIMIT 1000
RETURN properties(n1) AS target`,
		params: `{"p1":"ККЦ","p2":"WorkCenter"}`,
		rows:   []string{"CCM-1", "CONV-1", "CONV-2"},
	},
	{
		id:    "TC-E2",
		title: "оборудование выплавки партии П-1157",
		graph: "production",
		file:  "e2.json",
		cypher: `MATCH (n0:MaterialLot {num: $p1})<-[e1:MATERIAL]-(n1:SegmentResponse)
WITH n0, n1, e1
MATCH (n1)-[e2:EQUIPMENT]->(n2:Equipment)
WITH n0, n1, e1, n2
ORDER BY n2.code ASC
LIMIT 1000
RETURN properties(e1) AS steps_0_edge, properties(n2) AS steps_1_target`,
		params: `{"p1":"П-1157"}`,
		rows:   []string{"CONV-1"},
	},
	{
		id:    "TC-C1",
		title: "оборудование прокатки партий плавки П-1157",
		graph: "production",
		file:  "c1.json",
		cypher: `MATCH (n0:MaterialLot {num: $p1})-[e1:MATERIAL*3..3]->(n1:SegmentResponse)
WITH n0, n1
MATCH (n1)-[e2:EQUIPMENT]->(n2:Equipment)
WITH n0, n1, n2
ORDER BY n2.code ASC
LIMIT 1000
RETURN properties(n1) AS steps_0_target, properties(n2) AS steps_1_target`,
		params: `{"p1":"П-1157"}`,
		rows:   []string{"ROLL-Р-60311|DC-1", "ROLL-Р-60312|DC-2"},
	},
	{
		id:    "TC-C2",
		title: "партии на операциях агрегата DC-2 и их предшественники",
		graph: "production",
		file:  "c2.json",
		cypher: `MATCH (n0:Equipment {code: $p1})<-[e1:EQUIPMENT]-(n1:SegmentResponse)
WITH n0, n1
MATCH (n1)<-[e2:MATERIAL*1..3]-(n2:MaterialLot)
WITH n0, n1, n2
ORDER BY n2.num ASC
LIMIT 1000
RETURN properties(n1) AS steps_0_target, properties(n2) AS steps_1_target`,
		params: `{"p1":"DC-2"}`,
		rows: []string{
			"ROLL-Р-60312|П-1157", "ROLL-Р-60312|С-48214",
			"ROLL-Р-60314|П-1158", "ROLL-Р-60314|С-48216",
			"ROLL-Р-60316|П-1159", "ROLL-Р-60316|С-48218",
		},
	},
}

func (s scenario) name() string {
	return s.id + " " + s.title
}

func decodeQuery(t *testing.T, s scenario) any {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "examples", s.graph, s.file))
	require.NoError(t, err)

	raw, err := jsonx.Decode(data)
	require.NoError(t, err)

	return raw
}
