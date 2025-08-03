const bingus = "hello this is a nice long string thank you very much"

let idx = 0;
let output = [];

const strlen = bingus.length;

while (idx < strlen) {
	for (i = 0; i < 7; i++) {
		output.push(bingus[idx])

		idx++;

	}
	console.log("Read: " + output.join(""));
	output = [];
}



