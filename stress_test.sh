#!/bin/bash

# Config
TARGET_IP="127.0.0.1"
TARGET_PORT=2575
DEFAULT_COUNT=10

# Accept user input for num of messages or default
NUM_MESSAGES=${1:-$DEFAULT_COUNT}

echo "-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-"
echo "Starting HL7 message test..."
echo "Sending $NUM_MESSAGES simulated messages to $TARGET_IP:$TARGET_PORT"
echo "-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-"

START_BLOCK="\x0b"
END_BLOCK="\x1c\x0d"

send_message() {
	local index=$1
	local timestamp=$(date +"%Y%m%d%H%M%S")

	# Generate unique clinical IDs for packet
	local control_id="MSG_CTRL_${timestamp}_${index}"
	local patient_mrn="MRN-$((100000 + index))"
	local last_name="DOE"
	local first_name="PATIENT-${index}"

	# Builds a complete HL7 v2 ADT
	msh_segment="MSH|^~\\&|PARAGON|LOCAL_HOSP|||${timestamp}||ADT^A01|^~\\&|${control_id}|P|2.5"
    pid_segment="PID|1||${patient_mrn}^^^MRN||${last_name}^${first_name}^||19850101|M"
    pv1_segment="PV1|1|I|ED^ROOM_${index}^||||||||||||||||V_ID_${index}|"

	hl7_payload="${msh_segment}\n${pid_segment}\n${pv1_segment}"

	# Adds MLLP envelope bytes, "-e" forces echo to interpret backslash hex escapes
	mllp_packet=$(echo -e "${START_BLOCK}${hl7_payload}${END_BLOCK}")

	# Send MLLP packet and catch Go engine's ACK
	# -w 2 gives socket a 2sec timeout window
	echo -n "$mllp_packet" | nc -w 2 "$TARGET_IP" "$TARGET_PORT" > /dev/null

	if [ $? -eq 0 ]; then
		echo "Packet #${index} sent successfully. (ID: ${control_id})"
	else
		echo "Packet #${index} failed."
	fi
}

for ((i=1; i<=NUM_MESSAGES; i++))
do
	# The "&" at the end forks the function call into a background task, sending messages concurrently rather than
	# waiting for loop to finish before sending another.
	send_message "$i" &
done

# Wait for background threads to close before exiting script
wait
echo "Test complete."
echo "=)"