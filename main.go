package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

// Consts for MLLP wrapper
const (
	StartBlock = 0x0b // Vertical Tab (start of HL7 wrapper)
	EndBlock1 = 0x1c // File Separator
	EndBlock2 = 0x0d // Carriage Return (end of HL7 wrapper)
)


// All main is doing is keeping the TCP port open and passing messages to handleClient()
func main() {
	port:= ":2575"
	listener, err := net.Listen("tcp", port)
	if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
	}
	defer listener.Close() // Makes sure port is released when app stops

	for {
		// Accept() is a blocking call, everything stops here, when client connects, Accept() returns a net.Conn object assigned to var conn
		conn, err := listener.Accept() 
			if err != nil {
				log.Printf("Connection failed: %v", err)
				continue // If connection fails, skip to the next iteration to keep listening
			}

		go handleClient(conn) // Hands connection off to a goroutine
	}

}


func handleClient(conn net.Conn) {

	startTime := time.Now() // Start a "stop-watch" on each process
	
	defer conn.Close() // Makes sure socket is closed when func ends

	// Expandable bucket that allows continual appending of incoming bytes
	var messageBuffer bytes.Buffer 
	// Allocates a slice of bytes (data strucutre that contains a pointer to an array, a len, and a size cap) capped at 4KB
	buf := make([]byte, 4096) 

	for {
		n, err := conn.Read(buf) // Reads up to 4KB from the wire
		if n > 0 {
			// Takes only the bytes read (buf[:n]), appends it to messageBuffer, otherwise would also append any trailing 0s to fill 4KB
			messageBuffer.Write(buf[:n])
			// Look at what has been collected so far
			payload := messageBuffer.Bytes()
				// If last two bytes match MLLP end blocks, break
				if len(payload) >= 2 && payload[len(payload)-2] == EndBlock1 && payload[len(payload)-1] == EndBlock2 {
					break // Whole HL7 message receiver
				}
		}

		if err != nil {
			break
		}

	}

	// Now we have to strip the MLLP envelope before parsing or writing the data
	rawBytes := messageBuffer.Bytes()

		if len(rawBytes) > 2 && rawBytes[0] == StartBlock {
			cleanHL7Message := string(rawBytes[1: len(rawBytes)-2])
			fmt.Println("Message received. Generating ACK...")

			// Call helper func to generate ACK message
			generatedACK := generateACK(cleanHL7Message)

			// ACK message back to sender
			ackMessage := []byte{StartBlock}
			ackMessage = append(ackMessage, []byte(generatedACK)...)
			ackMessage = append(ackMessage, EndBlock1, EndBlock2)

			conn.Write(ackMessage)
			fmt.Println("Handshake complete.")
		}

	processingTime := time.Since(startTime) // End the "stop-watch"

	fmt.Printf("Processed client connection in: %v\n", processingTime)
}


// Extracts Message Control ID and Processing ID from incoming HL7 string
func extractMSHFields(incomingHL7 string) (controlID string, processingID string) {
	// Defaults in case parsing fails
	controlID = "UNKNOWN"
	processingID = "P"

	// Split incomingHL7 into lines
	lines := strings.Split(incomingHL7, "\n")
	if len(lines) == 0 {
		return 
	}

	// First line has to be MSH header
	mshLine := lines[0]
	if !strings.HasPrefix(mshLine, "MSH") {
		return
	}

	// Split MSH segment by pipe delimiter
	fields := strings.Split(mshLine, "|")

	// Control ID will be in the MSH-10 position (array index 9)
	if len(fields) > 9 {
		controlID = fields[9]
	}

	if len(fields) > 10 {
		processingID = fields[10]
	}

	return controlID, processingID
}


// Generates a realistic HL7v2 ACK payload
func generateACK(incomingHL7 string) string {
	// Use helper func to extract Control ID and Processing ID
	targetControlID, processingID := extractMSHFields(incomingHL7)

	// Healthcare standard format is YYYYMMDDHHMMSS
	timestamp := time.Now().Format("20060102150405")

	// Generate unique tracking ID
	myACKControlID := fmt.Sprintf("ACK_%d", time.Now().UnixNano())

	// Construct MSH segment
	msh := fmt.Sprintf("MSH|^~\\&|GO_ENGINE|SOME_HOSPITAL|||%s||ACK^A01^ACK|%s|%s|2.5",
			timestamp, myACKControlID, processingID)

	// Construct MSA segment
	msa := fmt.Sprintf("MSA|AA|%s|Message processed successfully by Go Engine", targetControlID)

	return msh + "\n" + msa + "\n"

}