let currentDate = new Date(2026, 0)

async function loadCalendar() {

  const month = currentDate.getMonth() + 1
  const year = currentDate.getFullYear()

  document.getElementById("monthYear").innerText =
    currentDate.toLocaleString('default', { month: 'long', year: 'numeric' })

  const res = await fetch(`/holidays/month/${month}`)
  const holidays = await res.json()

  const calendar = document.getElementById("calendar")
  const list = document.getElementById("holidayList")

  calendar.innerHTML = ""
  list.innerHTML = ""

  const daysInMonth = new Date(year, month, 0).getDate()
  const today = new Date()

  holidays.forEach(h => {
    const li = document.createElement("li")
    li.innerText = h.occasion
    list.appendChild(li)
  })

  for (let d = 1; d <= daysInMonth; d++) {

    let div = document.createElement("div")
    div.classList.add("day")
    div.innerText = d

    if (
      d === today.getDate() &&
      currentDate.getMonth() === today.getMonth() &&
      currentDate.getFullYear() === today.getFullYear()
    ) {
      div.classList.add("today")
    }

    holidays.forEach(h => {
      let holidayDate = new Date(h.date)

      if (holidayDate.getDate() === d) {
        div.classList.add("holiday")

        div.onclick = () => {
          document.getElementById("info").innerText =
            `🎉 ${h.occasion} (${holidayDate.toDateString()})`
        }
      }
    })

    calendar.appendChild(div)
  }
}

async function loadTodayStatus() {

  const res = await fetch(`/holidays/today`)
  const data = await res.json()

  const banner = document.getElementById("todayStatus")

  if (data.holiday) {
    banner.style.background = "#2ecc71"
    banner.innerText = data.message + " (" + data.occasion + ")"
  } else {
    banner.style.background = "#f39c12"
    banner.innerText = data.message
  }
}

function nextMonth(){
  currentDate.setMonth(currentDate.getMonth() + 1)
  loadCalendar()
}

function prevMonth(){
  currentDate.setMonth(currentDate.getMonth() - 1)
  loadCalendar()
}

loadCalendar()
loadTodayStatus()