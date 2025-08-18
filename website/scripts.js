console.log("Loaded")
let socket = new WebSocket("ws://localhost:6969/ws")

socket.onopen = function(e) {
  console.log("Websocket Route has been opened")
}

socket.onmessage = (event) => {
  if (event.data != "") {
    console.log(event.data)
  }
}

function TransferMessage() {
  if (name_input.value == "" || message_input.value == "" || room_input.value == "") {
    console.log("Missing inputs (TransferMessage)")
  } else {
    messageData = JSON.stringify({
      Content: message_input.value,
      User: { Username: name_input.value },
      Room: { Name: room_input.value }
    })

    socket.send(messageData)

  }
}

function UpdateRoom() {
  if (room_input.value == "") {
    console.log("Missing inputs (UpdateRoom)")
  } else {
    messageData = JSON.stringify({
      Room: { Name: room_input.value }
    })
    socket.send(messageData)
  }

}


