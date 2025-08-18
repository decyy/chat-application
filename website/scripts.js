console.log("Loaded")
let socket = new WebSocket("ws://localhost:6969/ws")

socket.onopen = function() {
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
    requestData = JSON.stringify({
      Type: "Message",
      Message: {
        Content: message_input.value,
        User: { Username: name_input.value },
        Room: { Name: room_input.value }
      }
    })

    socket.send(requestData)

  }
}

function RetrieveMessages() {
  if (room_input.value == "") {
    console.log("Missing inputs (UpdateRoom)")
  } else {
    console.log("Retrieve Request")
    requestData = JSON.stringify({
      Type: "Retrieve",
      Message: {
        Room: { Name: room_input.value }
      }
    })
    socket.send(requestData)
  }

}

function UpdateRoom() {
  if (room_input.value == "") {
    console.log("Missing inputs (UpdateRoom)")
  } else {
    console.log("Update Room Request")
    requestData = JSON.stringify({
      Type: "UpdateRoom",
      Message: {
        Room: { Name: room_input.value }
      }
    })
    socket.send(requestData)
  }

}


