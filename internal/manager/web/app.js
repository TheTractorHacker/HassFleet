/* HassFleet dashboard. Plain JavaScript, no build step. */
"use strict";

const REPO_URL = "https://github.com/TheTractorHacker/hassfleet-addons";
const ADD_REPO_LINK = "https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=" + encodeURIComponent(REPO_URL);

// Material Design Icons (the set Home Assistant uses).
const P = {
  battery: "M16,20H8V6H16M16.67,4H15V2H9V4H7.33A1.33,1.33 0 0,0 6,5.33V20.67C6,21.4 6.6,22 7.33,22H16.67A1.33,1.33 0 0,0 18,20.67V5.33C18,4.6 17.4,4 16.67,4M15,16H9V19H15V16Z",
  restart: "M12,4C14.1,4 16.1,4.8 17.6,6.3C20.7,9.4 20.7,14.5 17.6,17.6C15.8,19.5 13.3,20.2 10.9,19.9L11.4,17.9C13.1,18.1 14.9,17.5 16.2,16.2C18.5,13.9 18.5,10.1 16.2,7.7C15.1,6.6 13.5,6 12,6V10.6L7,5.6L12,0.6V4M6.3,17.6C3.7,15 3.3,11 5.1,7.9L6.6,9.4C5.5,11.6 5.9,14.4 7.8,16.2C8.3,16.7 8.9,17.1 9.6,17.4L9,19.4C8,19 7.1,18.4 6.3,17.6Z",
  autorenew: "M12,6V9L16,5L12,1V4A8,8 0 0,0 4,12C4,13.57 4.46,15.03 5.24,16.26L6.7,14.8C6.25,13.97 6,13 6,12A6,6 0 0,1 12,6M18.76,7.74L17.3,9.2C17.74,10.04 18,11 18,12A6,6 0 0,1 12,18V15L8,19L12,23V20A8,8 0 0,0 20,12C20,10.43 19.54,8.97 18.76,7.74Z",
  lifebuoy: "M19.79,15.41C20.74,13.24 20.74,10.75 19.79,8.59L17.05,9.83C17.65,11.21 17.65,12.78 17.06,14.17L19.79,15.41M15.42,4.21C13.25,3.26 10.76,3.26 8.59,4.21L9.83,6.94C11.22,6.35 12.79,6.35 14.18,6.95L15.42,4.21M4.21,8.58C3.26,10.76 3.26,13.24 4.21,15.42L6.95,14.17C6.35,12.79 6.35,11.21 6.95,9.82L4.21,8.58M8.59,19.79C10.76,20.74 13.25,20.74 15.42,19.78L14.18,17.05C12.8,17.65 11.22,17.65 9.84,17.06L8.59,19.79M12,2A10,10 0 0,1 22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2M12,8A4,4 0 0,0 8,12A4,4 0 0,0 12,16A4,4 0 0,0 16,12A4,4 0 0,0 12,8Z",
  menu: "M3,6H21V8H3V6M3,11H21V13H3V11M3,16H21V18H3V16Z",
  fleet: "M13,19H14A1,1 0 0,1 15,20H22V22H15A1,1 0 0,1 14,23H10A1,1 0 0,1 9,22H2V20H9A1,1 0 0,1 10,19H11V17H4A1,1 0 0,1 3,16V12A1,1 0 0,1 4,11H20A1,1 0 0,1 21,12V16A1,1 0 0,1 20,17H13V19M4,3H20A1,1 0 0,1 21,4V8A1,1 0 0,1 20,9H4A1,1 0 0,1 3,8V4A1,1 0 0,1 4,3M9,7H10V5H9V7M9,15H10V13H9V15M5,5V7H7V5H5M5,13V15H7V13H5Z",
  update: "M21,10.12H14.22L16.96,7.3C14.23,4.6 9.81,4.5 7.08,7.2C4.35,9.91 4.35,14.28 7.08,17C9.81,19.7 14.23,19.7 16.96,17C18.32,15.65 19,14.08 19,12.1H21C21,14.08 20.12,16.65 18.36,18.39C14.85,21.87 9.15,21.87 5.64,18.39C2.14,14.92 2.11,9.28 5.62,5.81C9.13,2.34 14.76,2.34 18.27,5.81L21,3V10.12M12.5,8V12.25L16,14.33L15.28,15.54L11,13V8H12.5Z",
  wrench: "M22.7,19L13.6,9.9C14.5,7.6 14,4.9 12.1,3C10.1,1 7.1,0.6 4.7,1.7L9,6L6,9L1.6,4.7C0.4,7.1 0.9,10.1 2.9,12.1C4.8,14 7.5,14.5 9.8,13.6L18.9,22.7C19.3,23.1 19.9,23.1 20.3,22.7L22.6,20.4C23.1,20 23.1,19.3 22.7,19Z",
  history: "M13.5,8H12V13L16.28,15.54L17,14.33L13.5,12.25V8M13,3A9,9 0 0,0 4,12H1L4.96,16.03L9,12H6A7,7 0 0,1 13,5A7,7 0 0,1 20,12A7,7 0 0,1 13,19C11.07,19 9.32,18.21 8.06,16.94L6.64,18.36C8.27,20 10.5,21 13,21A9,9 0 0,0 22,12A9,9 0 0,0 13,3",
  cog: "M12,15.5A3.5,3.5 0 0,1 8.5,12A3.5,3.5 0 0,1 12,8.5A3.5,3.5 0 0,1 15.5,12A3.5,3.5 0 0,1 12,15.5M19.43,12.97C19.47,12.65 19.5,12.33 19.5,12C19.5,11.67 19.47,11.34 19.43,11L21.54,9.37C21.73,9.22 21.78,8.95 21.66,8.73L19.66,5.27C19.54,5.05 19.27,4.96 19.05,5.05L16.56,6.05C16.04,5.66 15.5,5.32 14.87,5.07L14.5,2.42C14.46,2.18 14.25,2 14,2H10C9.75,2 9.54,2.18 9.5,2.42L9.13,5.07C8.5,5.32 7.96,5.66 7.44,6.05L4.95,5.05C4.73,4.96 4.46,5.05 4.34,5.27L2.34,8.73C2.21,8.95 2.27,9.22 2.46,9.37L4.57,11C4.53,11.34 4.5,11.67 4.5,12C4.5,12.33 4.53,12.65 4.57,12.97L2.46,14.63C2.27,14.78 2.21,15.05 2.34,15.27L4.34,18.73C4.46,18.95 4.73,19.03 4.95,18.95L7.44,17.94C7.96,18.34 8.5,18.68 9.13,18.93L9.5,21.58C9.54,21.82 9.75,22 10,22H14C14.25,22 14.46,21.82 14.5,21.58L14.87,18.93C15.5,18.67 16.04,18.34 16.56,17.94L19.05,18.95C19.27,19.03 19.54,18.95 19.66,18.73L21.66,15.27C21.78,15.05 21.73,14.78 21.54,14.63L19.43,12.97Z",
  refresh: "M17.65,6.35C16.2,4.9 14.21,4 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20C15.73,20 18.84,17.45 19.73,14H17.65C16.83,16.33 14.61,18 12,18A6,6 0 0,1 6,12A6,6 0 0,1 12,6C13.66,6 15.14,6.69 16.22,7.78L13,11H20V4L17.65,6.35Z",
  dots: "M12,16A2,2 0 0,1 14,18A2,2 0 0,1 12,20A2,2 0 0,1 10,18A2,2 0 0,1 12,16M12,10A2,2 0 0,1 14,12A2,2 0 0,1 12,14A2,2 0 0,1 10,12A2,2 0 0,1 12,10M12,4A2,2 0 0,1 14,6A2,2 0 0,1 12,8A2,2 0 0,1 10,6A2,2 0 0,1 12,4Z",
  magnify: "M9.5,3A6.5,6.5 0 0,1 16,9.5C16,11.11 15.41,12.59 14.44,13.73L14.71,14H15.5L20.5,19L19,20.5L14,15.5V14.71L13.73,14.44C12.59,15.41 11.11,16 9.5,16A6.5,6.5 0 0,1 3,9.5A6.5,6.5 0 0,1 9.5,3M9.5,5C7,5 5,7 5,9.5C5,12 7,14 9.5,14C12,14 14,12 14,9.5C14,7 12,5 9.5,5Z",
  plus: "M19,13H13V19H11V13H5V11H11V5H13V11H19V13Z",
  ok: "M12 2C6.5 2 2 6.5 2 12S6.5 22 12 22 22 17.5 22 12 17.5 2 12 2M10 17L5 12L6.41 10.59L10 14.17L17.59 6.58L19 8L10 17Z",
  alert: "M13,13H11V7H13M13,17H11V15H13M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2Z",
  offline: "M19.8 22.6L17.15 20H6.5Q4.2 20 2.6 18.4T1 14.5Q1 12.58 2.19 11.08 3.38 9.57 5.25 9.15 5.33 8.95 5.4 8.76 5.5 8.57 5.55 8.35L1.4 4.2L2.8 2.8L21.2 21.2M6.5 18H15.15L7.1 9.95Q7.05 10.23 7.03 10.5 7 10.73 7 11H6.5Q5.05 11 4.03 12.03 3 13.05 3 14.5 3 15.95 4.03 17 5.05 18 6.5 18M21.6 18.75L20.15 17.35Q20.58 17 20.79 16.54 21 16.08 21 15.5 21 14.45 20.27 13.73 19.55 13 18.5 13H17V11Q17 8.93 15.54 7.46 14.08 6 12 6 11.33 6 10.7 6.16 10.07 6.33 9.5 6.68L8.05 5.23Q8.93 4.63 9.91 4.31 10.9 4 12 4 14.93 4 16.96 6.04 19 8.07 19 11 20.73 11.2 21.86 12.5 23 13.78 23 15.5 23 16.5 22.63 17.31 22.25 18.15 21.6 18.75Z",
  chip: "M6,4H18V5H21V7H18V9H21V11H18V13H21V15H18V17H21V19H18V20H6V19H3V17H6V15H3V13H6V11H3V9H6V7H3V5H6V4M11,15V18H12V15H11M13,15V18H14V15H13M15,15V18H16V15H15Z",
  pkg: "M21,16.5C21,16.88 20.79,17.21 20.47,17.38L12.57,21.82C12.41,21.94 12.21,22 12,22C11.79,22 11.59,21.94 11.43,21.82L3.53,17.38C3.21,17.21 3,16.88 3,16.5V7.5C3,7.12 3.21,6.79 3.53,6.62L11.43,2.18C11.59,2.06 11.79,2 12,2C12.21,2 12.41,2.06 12.57,2.18L20.47,6.62C20.79,6.79 21,7.12 21,7.5V16.5M12,4.15L10.11,5.22L16,8.61L17.96,7.5L12,4.15M6.04,7.5L12,10.85L13.96,9.75L8.08,6.35L6.04,7.5M5,15.91L11,19.29V12.58L5,9.21V15.91M19,15.91V9.21L13,12.58V19.29L19,15.91Z",
  puzzle: "M20.5,11H19V7C19,5.89 18.1,5 17,5H13V3.5A2.5,2.5 0 0,0 10.5,1A2.5,2.5 0 0,0 8,3.5V5H4A2,2 0 0,0 2,7V10.8H3.5C5,10.8 6.2,12 6.2,13.5C6.2,15 5,16.2 3.5,16.2H2V20A2,2 0 0,0 4,22H7.8V20.5C7.8,19 9,17.8 10.5,17.8C12,17.8 13.2,19 13.2,20.5V22H17A2,2 0 0,0 19,20V16H20.5A2.5,2.5 0 0,0 23,13.5A2.5,2.5 0 0,0 20.5,11Z",
  lan: "M4,1C2.89,1 2,1.89 2,3V7C2,8.11 2.89,9 4,9H1V11H13V9H10C11.11,9 12,8.11 12,7V3C12,1.89 11.11,1 10,1H4M4,3H10V7H4V3M3,13V18L3,20H10V18H5V13H3M14,13C12.89,13 12,13.89 12,15V19C12,20.11 12.89,21 14,21H11V23H23V21H20C21.11,21 22,20.11 22,19V15C22,13.89 21.11,13 20,13H14M14,15H20V19H14V15Z",
  close: "M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z",
  copy: "M19,21H8V7H19M19,5H8A2,2 0 0,0 6,7V21A2,2 0 0,0 8,23H19A2,2 0 0,0 21,21V7A2,2 0 0,0 19,5M16,1H4A2,2 0 0,0 2,3V17H4V3H16V1Z",
  open: "M14,3V5H17.59L7.76,14.83L9.17,16.24L19,6.41V10H21V3M19,19H5V5H12V3H5C3.89,3 3,3.9 3,5V19A2,2 0 0,0 5,21H19A2,2 0 0,0 21,19V12H19V19Z",
  backup: "M12,3A9,9 0 0,0 3,12H0L4,16L8,12H5A7,7 0 0,1 12,5A7,7 0 0,1 19,12A7,7 0 0,1 12,19C10.5,19 9.09,18.5 7.94,17.7L6.5,19.14C8.04,20.3 9.94,21 12,21A9,9 0 0,0 21,12A9,9 0 0,0 12,3M14,12A2,2 0 0,0 12,10A2,2 0 0,0 10,12A2,2 0 0,0 12,14A2,2 0 0,0 14,12Z",
  account: "M16,17V19H2V17S2,13 9,13 16,17 16,17M12.5,7.5A3.5,3.5 0 1,0 9,11A3.5,3.5 0 0,0 12.5,7.5M15.94,13A5.32,5.32 0 0,1 18,17V19H22V17S22,13.37 15.94,13M15,4A3.39,3.39 0 0,0 13.07,4.59A5,5 0 0,1 13.07,10.41A3.39,3.39 0 0,0 15,11A3.5,3.5 0 0,0 15,4Z",
  chevron: "M8.59,16.58L13.17,12L8.59,7.41L10,6L16,12L10,18L8.59,16.58Z",
  palette: "M17.5,12A1.5,1.5 0 0,1 16,10.5A1.5,1.5 0 0,1 17.5,9A1.5,1.5 0 0,1 19,10.5A1.5,1.5 0 0,1 17.5,12M14.5,8A1.5,1.5 0 0,1 13,6.5A1.5,1.5 0 0,1 14.5,5A1.5,1.5 0 0,1 16,6.5A1.5,1.5 0 0,1 14.5,8M9.5,8A1.5,1.5 0 0,1 8,6.5A1.5,1.5 0 0,1 9.5,5A1.5,1.5 0 0,1 11,6.5A1.5,1.5 0 0,1 9.5,8M6.5,12A1.5,1.5 0 0,1 5,10.5A1.5,1.5 0 0,1 6.5,9A1.5,1.5 0 0,1 8,10.5A1.5,1.5 0 0,1 6.5,12M12,3A9,9 0 0,0 3,12A9,9 0 0,0 12,21A1.5,1.5 0 0,0 13.5,19.5C13.5,19.11 13.35,18.76 13.11,18.5C12.88,18.23 12.73,17.88 12.73,17.5A1.5,1.5 0 0,1 14.23,16H16A5,5 0 0,0 21,11C21,6.58 16.97,3 12,3Z",
  star: "M12,17.27L18.18,21L16.54,14.64L21.5,10.25L14.91,9.68L12,3.5L9.09,9.68L2.5,10.25L7.45,14.64L5.82,21L12,17.27Z",
  person: "M12,4A4,4 0 0,1 16,8A4,4 0 0,1 12,12A4,4 0 0,1 8,8A4,4 0 0,1 12,4M12,14C16.42,14 20,15.79 20,18V20H4V18C4,15.79 7.58,14 12,14Z",
  folder: "M10,4H4C2.89,4 2,4.89 2,6V18A2,2 0 0,0 4,20H20A2,2 0 0,0 22,18V8C22,6.89 21.1,6 20,6H12L10,4Z",
  link: "M3.9,12C3.9,10.29 5.29,8.9 7,8.9H11V7H7A5,5 0 0,0 2,12A5,5 0 0,0 7,17H11V15.1H7C5.29,15.1 3.9,13.71 3.9,12M8,13H16V11H8V13M17,7H13V8.9H17C18.71,8.9 20.1,10.29 20.1,12C20.1,13.71 18.71,15.1 17,15.1H13V17H17A5,5 0 0,0 22,12A5,5 0 0,0 17,7Z",
  key: "M7,14A2,2 0 0,1 5,12A2,2 0 0,1 7,10A2,2 0 0,1 9,12A2,2 0 0,1 7,14M12.65,10C11.83,7.67 9.61,6 7,6A6,6 0 0,0 1,12A6,6 0 0,0 7,18C9.61,18 11.83,16.33 12.65,14H17V18H21V14H23V10H12.65Z",
  bell: "M21,19V20H3V19L5,17V11C5,7.9 7.03,5.17 10,4.29C10,4.19 10,4.1 10,4A2,2 0 0,1 12,2A2,2 0 0,1 14,4C14,4.1 14,4.19 14,4.29C16.97,5.17 19,7.9 19,11V17L21,19M14,21A2,2 0 0,1 12,23A2,2 0 0,1 10,21",
  shield: "M12,1L3,5V11C3,16.55 6.84,21.74 12,23C17.16,21.74 21,16.55 21,11V5L12,1M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z",
  download: "M5,20H19V18H5M19,9H15V3H9V9H5L12,16L19,9Z",
  check: "M21,7L9,19L3.5,13.5L4.91,12.09L9,16.17L19.59,5.59L21,7Z",
  back: "M20,11V13H8L13.5,18.5L12.08,19.92L4.16,12L12.08,4.08L13.5,5.5L8,11H20Z",
  pencil: "M20.71,7.04C21.1,6.65 21.1,6 20.71,5.63L18.37,3.29C18,2.9 17.35,2.9 16.96,3.29L15.12,5.12L18.87,8.87M3,17.25V21H6.75L17.81,9.93L14.06,6.18L3,17.25Z",
  info: "M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z",
  sun: "M12,7A5,5 0 0,1 17,12A5,5 0 0,1 12,17A5,5 0 0,1 7,12A5,5 0 0,1 12,7M12,9A3,3 0 0,0 9,12A3,3 0 0,0 12,15A3,3 0 0,0 15,12A3,3 0 0,0 12,9M12,2L14.39,5.42C13.65,5.15 12.84,5 12,5C11.16,5 10.35,5.15 9.61,5.42L12,2M3.34,7L7.5,6.65C6.9,7.16 6.36,7.78 5.94,8.5C5.5,9.24 5.25,10 5.11,10.79L3.34,7M3.36,17L5.12,13.23C5.26,14 5.53,14.78 5.95,15.5C6.37,16.24 6.91,16.86 7.5,17.37L3.36,17M20.65,7L18.88,10.79C18.74,10 18.47,9.23 18.05,8.5C17.63,7.78 17.1,7.15 16.5,6.64L20.65,7M20.64,17L16.5,17.36C17.09,16.85 17.62,16.22 18.04,15.5C18.46,14.77 18.73,14 18.87,13.21L20.64,17M12,22L9.59,18.56C10.33,18.83 11.14,19 12,19C12.82,19 13.63,18.83 14.37,18.56L12,22Z",
  moon: "M17.75,4.09L15.22,6.03L16.13,9.09L13.5,7.28L10.87,9.09L11.78,6.03L9.25,4.09L12.44,4L13.5,1L14.56,4L17.75,4.09M21.25,11L19.61,12.25L20.2,14.23L18.5,13.06L16.8,14.23L17.39,12.25L15.75,11L17.81,10.95L18.5,9L19.19,10.95L21.25,11M18.97,15.95C19.8,15.87 20.69,17.05 20.16,17.8C19.84,18.25 19.5,18.67 19.08,19.07C15.17,23 8.84,23 4.94,19.07C1.03,15.17 1.03,8.83 4.94,4.93C5.34,4.53 5.76,4.17 6.21,3.85C6.96,3.32 8.14,4.21 8.06,5.04C7.79,7.9 8.75,10.87 10.95,13.06C13.14,15.26 16.1,16.22 18.97,15.95M17.33,17.97C14.5,17.81 11.7,16.64 9.53,14.5C7.36,12.31 6.2,9.5 6.04,6.68C3.23,9.82 3.34,14.64 6.35,17.66C9.37,20.67 14.19,20.78 17.33,17.97Z",
  eye: "M12,9A3,3 0 0,0 9,12A3,3 0 0,0 12,15A3,3 0 0,0 15,12A3,3 0 0,0 12,9M12,17A5,5 0 0,1 7,12A5,5 0 0,1 12,7A5,5 0 0,1 17,12A5,5 0 0,1 12,17M12,4.5C7,4.5 2.73,7.61 1,12C2.73,16.39 7,19.5 12,19.5C17,19.5 21.27,16.39 23,12C21.27,7.61 17,4.5 12,4.5Z",
  mail: "M22 6C22 4.9 21.1 4 20 4H4C2.9 4 2 4.9 2 6V18C2 19.1 2.9 20 4 20H20C21.1 20 22 19.1 22 18V6M20 6L12 11L4 6H20M20 18H4V8L12 13L20 8V18Z",
  arrow: "M4,11V13H16L10.5,18.5L11.92,19.92L19.84,12L11.92,4.08L10.5,5.5L16,11H4Z",
  up: "M13,20H11V8L5.5,13.5L4.08,12.08L12,4.16L19.92,12.08L18.5,13.5L13,8V20Z",
  auto: "M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20V4Z",
  logout: "M17 7L15.59 8.41L18.17 11H8V13H18.17L15.59 15.58L17 17L22 12M4 5H12V3H4C2.9 3 2 3.9 2 5V19C2 20.1 2.9 21 4 21H12V19H4V5Z",
};
const ic = (name, cls = "") => `<svg class="i ${cls}" viewBox="0 0 24 24" aria-hidden="true"><path d="${P[name]}"/></svg>`;

const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const $ = (sel, root = document) => root.querySelector(sel);
const app = () => document.getElementById("app");

const sentence = (s) => s.charAt(0).toUpperCase() + s.slice(1);

// ---- the install's name and mark ---------------------------------------------
// The MSP's own (Settings › Branding), or HassFleet. The page is served with
// that name as its title, for before the state is read.
const PAGE_NAME = document.title || "HassFleet";
const brand = () => (S.me && S.me.brand) || {};
const brandName = () => brand().name || PAGE_NAME;
const brandHtml = () => esc(brandName()); // the name is typed text: never into HTML without this
// named puts the name into a sentence written with "HassFleet"; namedHtml does
// so in HTML. The connector and its option keep their names, which is what they
// are called in Home Assistant.
const PRODUCT = /(Allow opening from )?HassFleet( Connector)?/g;
const withName = (s, name) => String(s ?? "").replace(PRODUCT, (all, option, connector) => option || connector ? all : name);
const named = (s) => withName(s, brandName());
const namedHtml = (s) => withName(s, brandHtml());

async function api(method, path, body, poll = false) {
  const opts = { method, headers: { "X-HassFleet": "1" }, credentials: "same-origin" };
  if (poll) opts.headers["X-HassFleet-Poll"] = "1";
  if (body !== undefined) {
    opts.headers["Content-Type"] = "application/json";
    opts.body = JSON.stringify(body);
  }
  let res;
  try { res = await fetch(path, opts); } catch (_) { throw unreachable(); }
  let data = null;
  try { data = await res.json(); } catch (_) { /* empty */ }
  if (!res.ok) {
    // An error without HassFleet's words comes from something in between.
    if (res.status >= 500 && !(data && data.error)) throw unreachable();
    if (res.status === 401 && S.me && S.me.logged_in && !path.startsWith("/api/login")) {
      setDown(false);
      S.me.logged_in = false;
      sayBox.textContent = "";
      closeDialog(); // also stops what a dialog keeps asking for
      render();
    }
    // HTTPS became required while this page was open over plain HTTP.
    if (res.status === 403 && data && data.https_required && S.me && !S.me.https_required) {
      S.me.https_required = true;
      S.me.logged_in = false;
      sayBox.textContent = "";
      closeDialog();
      render();
    }
    const msg = named((data && data.error) || `Request failed (${res.status})`);
    const err = new Error(sentence(msg));
    if (res.status === 403 && data && data.confirm) err.confirm = true; // see confirmItsYou
    // Accounts without a password confirm a sensitive step at the provider.
    if (res.status === 403 && data && data.sso_confirm) { confirmWithSSO(data.sso_confirm); err.message = "Confirm it's you first"; }
    throw err;
  }
  return data;
}

// While HassFleet cannot be reached, the pages keep what was read before and a
// bar under the header says from when that is.
function setDown(down) { S.down = down; showDown(); }
function showDown() {
  const bar = $("#down");
  if (!bar) return;
  const text = S.down ? `Cannot reach ${brandName()}.${S.loadedAt ? ` Showing data from ${hm(S.loadedAt)}.` : ""} Retrying.` : "";
  if (bar.textContent !== text) bar.textContent = text;
  bar.hidden = !S.down;
}
function unreachable() {
  setDown(true);
  const err = new Error(`Cannot reach ${brandName()}`);
  err.unreachable = true;
  return err;
}
const loading = () => S.down ? `Could not load this. ${brandHtml()} tries again by itself.` : "Loading…";

// A message is a line of its own under the header, a dialog's title or above a
// sign-in form, so that it never lies over a button.
let toastLine = null;
function toast(msg) {
  if (toastLine) toastLine.remove();
  const t = document.createElement("div");
  t.className = "toast";
  t.setAttribute("role", "status");
  t.textContent = msg;
  toastLine = t;
  placeToast();
  setTimeout(() => { t.remove(); if (toastLine === t) toastLine = null; }, Math.min(12000, Math.max(4000, msg.length * 60)));
}
// placeToast keeps the message in sight when what held it is drawn anew.
function placeToast() {
  if (!toastLine) return;
  const box = $(".signin-box");
  const host = $("#dialog .dh") || $(".appbar") || box || document.body;
  if (toastLine.parentNode === host) return;
  if (host === box) host.prepend(toastLine); else host.append(toastLine);
}

// dayText is a day in a sentence: "today", "3 days ago".
function dayText(iso) {
  const day = (d) => new Date(d.getFullYear(), d.getMonth(), d.getDate(), 12).getTime();
  const days = Math.round((day(new Date()) - day(new Date(iso))) / 86400000);
  return days <= 0 ? "today" : days === 1 ? "yesterday" : `${days} days ago`;
}

// Dates are written one way everywhere, without seconds. whenText is the same
// inside a sentence.
const hm = (t) => new Date(t).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
// dateText is a day: "27 Dec", with the year when it is not this one.
function dateText(t, year) {
  const d = new Date(t);
  return d.toLocaleDateString("en-GB", { day: "numeric", month: "short", ...(year || d.getFullYear() !== new Date().getFullYear() ? { year: "numeric" } : {}) });
}
const fullText = (t) => `${dateText(t, true)}, ${hm(t)}`;
// stamp is a moment in a list: "Today 05:25", "Yesterday 08:22", "27 Dec, 12:19".
function stamp(t) {
  const d = new Date(t), today = new Date();
  const y = new Date(today); y.setDate(today.getDate() - 1);
  if (d.toDateString() === today.toDateString()) return `Today ${hm(d)}`;
  if (d.toDateString() === y.toDateString()) return `Yesterday ${hm(d)}`;
  return `${dateText(d)}, ${hm(d)}`;
}
// ago is how long ago something happened, for a value that stands by itself.
function ago(iso) {
  if (!iso) return "";
  const s = (Date.now() - new Date(iso).getTime()) / 1000;
  if (s < 60) return "Just now";
  if (s < 3600) return `${Math.floor(s / 60)} min ago`;
  const text = stamp(iso);
  if (/^(Today|Yesterday)/.test(text)) return text;
  const days = Math.floor(s / 86400);
  return days < 30 ? `${days} days ago` : dateText(iso);
}

// navigator.clipboard only exists on HTTPS and localhost; HassFleet is often
// opened over plain http://<ip>:8080, so fall back to a hidden textarea.
async function copyText(text, fallbackEl) {
  if (navigator.clipboard && window.isSecureContext) {
    try { await navigator.clipboard.writeText(text); return toast("Copied"); } catch (_) { /* try the fallback */ }
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.style.cssText = "position:fixed;top:0;left:0;width:1px;height:1px;opacity:0";
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand("copy"); } catch (_) { ok = false; }
  ta.remove();
  if (ok) return toast("Copied");
  if (fallbackEl) {
    const r = document.createRange();
    r.selectNodeContents(fallbackEl);
    const sel = getSelection(); sel.removeAllRanges(); sel.addRange(r);
  }
  toast("Press Ctrl+C to copy the selected text");
}

// ---- theme ------------------------------------------------------------------
const THEME_LABEL = { auto: "Follow system", light: "Light", dark: "Dark" };
const THEME_ICON = { auto: "auto", light: "sun", dark: "moon" };
function getTheme() { try { return localStorage.getItem("hf-theme") || "auto"; } catch (_) { return "auto"; } }
function setTheme(t) {
  try { if (t === "auto") localStorage.removeItem("hf-theme"); else localStorage.setItem("hf-theme", t); } catch (_) { /* not saved */ }
  if (t === "auto") document.documentElement.removeAttribute("data-theme");
  else document.documentElement.setAttribute("data-theme", t);
  themeColor();
}
// The browser's own bar takes the header's colour, whatever the theme or accent.
function themeColor() {
  plateLogos();
  const meta = document.querySelector("meta[name=theme-color]");
  const head = getComputedStyle(document.documentElement).getPropertyValue("--head").trim();
  if (meta && head) meta.content = head;
}
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", themeColor);

// A logo lies on what is behind it. One that would be lost there, such as a
// black one on a dark header, gets a plate: white, or dark on a light ground.
function plateLogo(img) {
  img.classList.remove("plate", "dk");
  let back = null;
  for (let el = img.parentElement; el && !back; el = el.parentElement) {
    const c = (getComputedStyle(el).backgroundColor.match(/[\d.]+/g) || []).map(Number);
    if (c.length === 3 || c[3] > 0.5) back = c;
  }
  if (!back) return;
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 48;
  const g = canvas.getContext("2d");
  g.drawImage(img, 0, 0, 48, 48);
  const px = g.getImageData(0, 0, 48, 48).data;
  const lum = (r, gr, b) => [r, gr, b].reduce((sum, v, n) => {
    const x = v / 255;
    return sum + [0.2126, 0.7152, 0.0722][n] * (x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4);
  }, 0);
  const under = lum(...back);
  let drawn = 0, clear = 0;
  for (let n = 0; n < px.length; n += 4) {
    if (px[n + 3] < 128) continue;
    const l = lum(px[n], px[n + 1], px[n + 2]);
    drawn++;
    if ((Math.max(l, under) + 0.05) / (Math.min(l, under) + 0.05) >= 1.8) clear++;
  }
  if (drawn && clear / drawn < 0.06) img.classList.add("plate", ...(under > 0.4 ? ["dk"] : []));
}
const plateLogos = () => document.querySelectorAll("img.logo.own").forEach((img) => img.complete && img.naturalWidth && plateLogo(img));
document.addEventListener("load", (e) => { if (e.target.matches && e.target.matches("img.logo.own")) plateLogo(e.target); }, true);

// The mark is drawn here so that it takes the accent's colours. An uploaded
// logo takes its place, with or without the name beside it.
const MARK = `<svg class="logo" viewBox="0 0 34 34" aria-hidden="true" focusable="false"><rect width="34" height="34" rx="10"/><path d="M7 19l6-5 6 5v8H7z"/><path d="M17 13.5l5-4.5 6 5v13h-7v-8.5z"/></svg>`;
const logo = () => brand().logo ? `<img class="logo own" src="${esc(brand().logo)}" alt="${brand().show_name ? "" : brandHtml()}">` : MARK;
const brandMark = () => `${logo()}${brand().logo && !brand().show_name ? "" : `<span class="brandname">${brandHtml()}</span>`}`;
const fileName = (name) => name.toLowerCase().replace(/[^\p{L}\p{N}]+/gu, "-").replace(/^-+|-+$/g, "") || "hassfleet";

// applyBrand puts the name, icon and colours of the state on the page.
function applyBrand() {
  const b = brand();
  document.title = brandName();
  const icon = document.querySelector("link[rel=icon]");
  if (icon && b.icon && icon.getAttribute("href") !== b.icon) {
    icon.type = b.logo ? "image/png" : "image/svg+xml";
    icon.href = b.icon;
  }
  const css = $("#brand-css"), href = `brand.css?v=${b.rev || ""}`;
  if (css && css.getAttribute("href") !== href) {
    css.onload = themeColor;
    css.href = href;
  }
}

function isLoopback(addr) {
  const host = String(addr || "").replace(/^https?:\/\//i, "").replace(/:\d+$/, "").replace(/^\[|\]$/g, "").toLowerCase();
  return host === "localhost" || host === "::1" || host.startsWith("127.");
}

// ---- state --------------------------------------------------------------

const S = {
  me: null,
  instances: [],
  filters: {},         // search boxes, by page
  cust: "",            // the customer staff look at, "none" or "" for all
  tile: "",            // the count picked on the overview
  showAll: {},         // long lists that were asked for in full
  open: new Set(),     // folded parts that are open
  jump: "",            // the part of a home's page to show
  pickedUpdates: {},   // instanceId -> Set(entity_id) the user unticked
  backupFirst: true,
  events: [],
  groups: [],          // the customers
  users: null,
  settings: null,
  down: false,         // HassFleet did not answer the last time
  loadedAt: null,      // when the homes were last read
  eventsFailed: false, // what happened could not be read
  shownHash: "",       // the page last drawn
  starting: {},        // homes an installation is being asked for
  startedHere: new Set(),
  reached: {},         // how far each installing update got, so bars only go on
  barsAt: {},          // the width each bar last had on screen
  since: {},           // when a one-off animation started, on the page's clock
  fresh: new Set(),    // outcomes that came in while the page was open
  quarter: {},         // the last quarter of an update that was read aloud
};

const MODE_LABEL = { app: "Connector app", docker: "Docker connector", direct: "Direct" };

function route() {
  const h = location.hash.replace(/^#\/?/, "");
  if (h.startsWith("instance/")) { S.detailId = decodeURIComponent(h.slice(9)); return "instance"; }
  if (h.startsWith("invite/")) { S.inviteToken = h.slice(7); return "invite"; }
  S.settingsTab = "";
  if (h === "users") { history.replaceState(null, "", "#/settings/people"); S.settingsTab = "people"; return "settings"; }
  if (h.startsWith("settings/")) {
    const tab = h.slice(9);
    if (settingsFor().some((x) => x.id === tab)) S.settingsTab = tab;
    return "settings";
  }
  if (!isCustomer() && (h === "customers" || h.startsWith("customers/"))) {
    const [id, sub] = h.slice(10).split("/");
    S.custId = decodeURIComponent(id || "");
    S.custPreview = sub === "preview" && isAdmin();
    return S.custId ? "customer" : "customers";
  }
  const pages = isCustomer() ? ["fleet", "updates", "activity", "settings"] : ["fleet", "updates", "repairs", "activity", "settings"];
  return pages.includes(h) ? h : "fleet";
}

// The address to open a home's own Home Assistant, if one is known:
// the one set by hand, then what Home Assistant reports about itself.
function haURL(i) {
  // A customer's people open their homes through HassFleet only.
  if (isCustomer()) return "";
  const st = i.status || {};
  for (const u of [i.open_url, st.external_url, st.remote_url, st.internal_url, i.url, st.local_url]) if (u && /^https?:\/\//i.test(u)) return u.replace(/\/+$/, "");
  return "";
}
function autoURL(i) { return haURL({ ...i, open_url: "" }); }

// ---- where a link leads ---------------------------------------------------------
// The addresses of a home's Home Assistant, its devices and release notes are
// what the home itself reports. Whoever controls a home can point them anywhere,
// such as at a copy of a sign-in page, so the destination is shown, and an
// unfamiliar one is asked about first.

function linkParts(u) { try { return new URL(u); } catch (_) { return null; } }
const destOf = (u) => { const p = linkParts(u); return p ? p.host : ""; };

// localHost: a name or address that only a local network has.
function localHost(host) {
  const h = host.replace(/^\[|\]$/g, "").replace(/\.$/, "").toLowerCase();
  if (h.includes(":")) return /^(f[cd]|fe[89ab])/.test(h) || h === "::1";
  if (/^\d+\.\d+\.\d+\.\d+$/.test(h)) return /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.|169\.254\.|127\.|100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.)/.test(h);
  return !h.includes(".") || /\.(local|lan|internal|home\.arpa|localdomain|fritz\.box)$/.test(h);
}

// linkOdd is what is strange about where u leads, or "".
function linkOdd(u) {
  const p = linkParts(u);
  if (!p) return "";
  if (p.username || p.password) return "This address holds a user name, which can disguise where it leads.";
  if (p.host === location.host) return `This is ${brandName()}'s own address, not one of the home.`;
  if (/(^|\.)xn--/.test(p.hostname)) return "This name has special letters, which can make it look like another name.";
  if (p.protocol === "http:" && !localHost(p.hostname)) return "This connection is not encrypted.";
  return "";
}

// The destinations that were agreed to in this browser, per home.
function agreed() { try { return JSON.parse(localStorage.getItem("hf-links")) || {}; } catch (_) { return {}; } }
function agree(key, host) {
  const all = agreed();
  all[key] = [...(all[key] || []).filter((h) => h !== host), host].slice(-5);
  try { localStorage.setItem("hf-links", JSON.stringify(all)); } catch (_) { /* asked again next time */ }
}

// askBefore is why to ask before going to u, or "". kind is address (of the
// home's Home Assistant), device (a device's own page) or note (a web page to
// read). An address that staff typed in, or one on a local network or at Home
// Assistant Cloud, is what is expected.
function askBefore(i, u, kind) {
  const p = linkParts(u);
  if (!p || !i) return linkOdd(u);
  const seen = agreed()[`${kind}:${i.id}`] || [];
  if (!p.username && !p.password && seen.includes(p.host)) return "";
  const odd = linkOdd(u);
  if (odd || kind === "note") return odd;
  if ([i.open_url, i.url].some((typed) => typed && destOf(typed) === p.host) || localHost(p.hostname) || p.hostname.endsWith(".ui.nabu.casa")) return "";
  if (kind === "device") return "The home reports this address for a device, and it is not on a local network.";
  return seen.length ? `This home now reports another address than the one you opened before (${seen[seen.length - 1]}).`
    : "The home reports this address itself, and you have not opened it from this browser before.";
}

// leave asks, and opens u when that is agreed to.
async function leave(i, u, kind, why) {
  const host = destOf(u);
  if (!(await confirmDialog("Check where this leads", `${esc(why)}<br><br>It opens <b class="mono">${esc(host)}</b>. Only sign in there when you know this address.`, "Open"))) return;
  if (i) agree(`${kind}:${i.id}`, host);
  window.open(u, "_blank", "noopener");
}
// outLink is what an <a> to a destination a home reports carries.
const outLink = (i, u, kind = "address") => `href="${esc(u)}" target="_blank" rel="noopener noreferrer" data-ext="${kind}" data-home="${esc(i.id)}" title="Opens ${esc(destOf(u))}"`;
for (const type of ["click", "auxclick"]) {
  document.addEventListener(type, (e) => {
    const a = e.target.closest("a[data-ext]");
    if (!a || e.button > 1) return;
    const i = S.instances.find((x) => x.id === a.dataset.home);
    const why = askBefore(i, a.href, a.dataset.ext);
    if (!why) return;
    e.preventDefault();
    leave(i, a.href, a.dataset.ext, why);
  });
}

async function addressDialog(i) {
  const auto = autoURL(i);
  const d = openDialog("Home Assistant address", `
    <form id="oa-form" novalidate><p class="muted" style="margin-top:0">The address you use to open ${esc(i.name)} in a browser. ${brandHtml()} uses it for <b>Open Home Assistant</b> and the links in Repairs.</p>
    <div class="field"><label for="oa">Address</label><input id="oa" autocomplete="off" data-bwignore type="url" maxlength="300" placeholder="${esc(auto || "https://….ui.nabu.casa or http://192.168.1.10:8123")}" value="${esc(i.open_url || "")}"></div>
    <p class="muted">${auto ? `Leave it empty to use <span class="mono">${esc(auto)}</span>, which Home Assistant reports.` : "Home Assistant does not report an address. Set one under Settings › System › Network there, or enter it here."}</p></form>`,
    `<button class="btn plain" type="button" data-r="0">Cancel</button><button class="btn filled" type="submit" form="oa-form">Save</button>`);
  $("#oa").focus();
  d.el.addEventListener("click", (e) => { if (e.target.closest("[data-r]")) closeDialog(); });
  $("#oa-form").onsubmit = async (e) => {
    e.preventDefault();
    try {
      await api("PATCH", `/api/instances/${i.id}`, { open_url: $("#oa").value.trim() });
      if (d.el.isConnected) closeDialog();
      toast("Address saved"); refreshAll();
    } catch (err) { toast(err.message); }
  };
}
// tokenDialog replaces the access token of a direct instance, and its address.
async function tokenDialog(i) {
  const d = openDialog("Address and token", `
    <form id="tk-form" novalidate><p class="muted" style="margin-top:0">${brandHtml()} connects to ${esc(i.name)} with a long-lived access token. Use one of an <b>administrator</b>: Home Assistant only shows repairs and logs to an administrator.</p>
    <ol class="steps"><li><div>Log in to that Home Assistant as an administrator.</div></li>
      <li><div>Open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token.</div></li>
      <li><div>Paste it below. ${brandHtml()} checks it before saving it, and you can delete the old token in Home Assistant afterwards.</div></li></ol>
    <div class="field"><label for="tu">Address</label><input id="tu" data-bwignore type="url" value="${esc(i.url || "")}" spellcheck="false" autocomplete="off"><span class="hint">Change it when Home Assistant moved or the address redirects. A change needs a token too.</span></div>
    <div class="field"><label for="tk">New long-lived access token</label><textarea id="tk" data-bwignore spellcheck="false" autocomplete="off"></textarea><span class="hint">Stored encrypted.</span></div></form>`,
    `<button class="btn plain" type="button" data-r="0">Cancel</button><button class="btn filled" type="submit" form="tk-form">Save</button>`);
  $("#tk").focus();
  d.el.addEventListener("click", (e) => { if (e.target.closest("[data-r]")) closeDialog(); });
  $("#tk-form").onsubmit = async (e) => {
    e.preventDefault();
    const b = d.actions.querySelector("[type=submit]");
    b.disabled = true; b.textContent = "Checking…";
    try {
      const url = $("#tu").value.trim();
      await api("PUT", `/api/instances/${i.id}/token`, { token: $("#tk").value.trim(), url: url === i.url ? "" : url, was: i.url });
      if (d.el.isConnected) closeDialog();
      toast(named("Saved. HassFleet now connects with it.")); refreshAll();
    } catch (err) { toast(err.message); b.disabled = false; b.textContent = "Save"; }
  };
}

// ---- restart ------------------------------------------------------------------------

const RESTART = {
  core: { icon: "restart", title: "Restart Home Assistant", text: "Checks the configuration first. Automations stop for about a minute.", ok: "Restart",
    confirm: "Home Assistant checks its configuration and restarts. Automations stop for about a minute. HassFleet waits until it is back and tells you." },
  safe_mode: { icon: "lifebuoy", title: "Restart in safe mode", text: "Without custom integrations and themes, to find out what breaks.", ok: "Restart in safe mode",
    confirm: "Home Assistant restarts without custom integrations, custom cards and themes. Restart it normally afterwards to get them back." },
  host: { icon: "autorenew", title: "Reboot the machine", text: "Restarts the whole device with all apps. A few minutes.", ok: "Reboot",
    confirm: "The whole machine restarts, with Home Assistant and all apps. HassFleet checks the configuration first, waits until it is back and tells you." },
};
const RESTARTING = { core: "Restarting Home Assistant", safe_mode: "Restarting in safe mode", host: "Rebooting the machine" };
const canReboot = (i) => i.status && ["Home Assistant OS", "Supervised"].includes(i.status.install_type);
// A backup waits or runs, or Home Assistant is busy with a backup or restore.
const backupRunning = (i) => !!(i.backing_up || (!i.not_running && i.status && i.status.backup.busy));
const canRestartNow = (i) => !isCustomer() && can(i, "update") && i.online && i.status && !denies(i, "restart") && !i.restarting && !i.updating && !backupRunning(i);
const COPY_CUT = "HassFleet is copying a backup, which a restart cuts off.";

// ---- picking homes for a bulk action ------------------------------------------------

// The server takes no more in one go.
const MAX_PICK = 200;

// pickHtml is the list of homes to tick in a bulk dialog. Nothing is ticked at
// the start, and each row says whose home it is. note is a second line of its
// own for a home, such as why it cannot be ticked.
function pickHtml(list, ok, note) {
  const custs = new Map();
  for (const i of list) if (custName(i)) custs.set(custKey(i), custName(i));
  const options = [...custs].sort((a, b) => a[1].localeCompare(b[1], undefined, { numeric: true }));
  const at = custs.has(custOn()) ? custOn() : "";
  return `<div class="pickbox">
    ${custs.size > 1 ? `<div class="field"><label for="pk-cust">Customer</label><select id="pk-cust" class="select"><option value="">All customers</option>${options.map(([v, l]) => `<option value="${esc(v)}" ${v === at ? "selected" : ""}>${esc(l)}</option>`).join("")}</select></div>` : ""}
    ${list.length > 8 ? `<label class="fbox">${ic("magnify", "s")}<input type="search" data-pfilter autocomplete="off" data-bwignore placeholder="Search homes or customers" aria-label="Search homes or customers"></label>` : ""}
    ${list.length > 1 ? `<div class="pick-tools"><button type="button" class="btn plain" data-pick="all">Tick all shown</button><button type="button" class="btn plain" data-pick="none">Untick all</button></div>` : ""}
    <div class="picks">${list.map((i) => {
      const can = ok(i), more = note(i, can);
      return `<label class="li short" data-name="${esc(`${i.name} ${custName(i)}`.toLowerCase())}" data-cust="${esc(custKey(i))}"><input type="checkbox" name="inst" value="${esc(i.id)}" ${can ? "" : "disabled"}><span class="txt"><span class="t1" style="display:block">${esc(i.name)}</span>${custName(i) ? `<span class="t2" style="display:block">${esc(custName(i))}</span>` : ""}${more}</span></label>`;
    }).join("")}</div>
    <p class="muted small" data-left role="status" hidden></p></div>`;
}

// pickWire makes such a list work, calling changed with the homes that are
// ticked and can be seen: one that the search or the customer choice hides is
// left out of the action.
function pickWire(d, list, changed) {
  const root = d.body.querySelector(".pickbox");
  const rows = [...root.querySelectorAll(".picks [data-cust]")];
  const box = (row) => row.querySelector("input");
  const sync = () => {
    const q = (root.querySelector("[data-pfilter]")?.value || "").trim().toLowerCase();
    const c = root.querySelector("#pk-cust")?.value || "";
    for (const r of rows) r.hidden = (!!q && !r.dataset.name.includes(q)) || (!!c && r.dataset.cust !== c);
    const left = rows.filter((r) => r.hidden && box(r).checked).length;
    const note = root.querySelector("[data-left]");
    note.hidden = !left;
    note.textContent = left ? `${plural(left, "ticked home")} not shown here ${left === 1 ? "is" : "are"} left out.` : "";
    changed(rows.filter((r) => !r.hidden && box(r).checked).map((r) => list.find((i) => i.id === box(r).value)).filter(Boolean));
  };
  root.addEventListener("input", sync);
  root.addEventListener("change", sync);
  root.addEventListener("click", (e) => {
    const b = e.target.closest("[data-pick]");
    if (!b) return;
    for (const r of rows) {
      if (b.dataset.pick === "none") box(r).checked = false;
      else if (!r.hidden && !box(r).disabled) box(r).checked = true;
    }
    sync();
  });
  sync();
}

// pickedWho says how many homes of whom are picked, such as "3 homes of 2
// customers".
function pickedWho(homes) {
  const names = [...new Set(homes.map(custName))];
  const theirs = names.filter((n) => n && n !== "No customer"), loose = names.includes("No customer");
  const of = theirs.length === 1 ? ` of ${theirs[0]}` : theirs.length ? ` of ${theirs.length} customers` : "";
  return `${plural(homes.length, "home")}${of}${loose ? `${of ? " and" : ""} without a customer` : ""}`;
}

// pickedList names them, per customer.
function pickedList(homes) {
  const by = new Map();
  for (const i of homes) by.set(custName(i), [...(by.get(custName(i)) || []), i.name]);
  return `<ul class="pick-sum">${[...by].sort((a, b) => a[0].localeCompare(b[0], undefined, { numeric: true })).map(([who, names]) =>
    `<li>${who ? `<b>${esc(who === "No customer" ? "Without a customer" : who)}</b> (${names.length}): ` : ""}${names.map(esc).join(", ")}</li>`).join("")}</ul>`;
}

// lastLook takes the place of a bulk dialog's choices with what is about to be
// done, to which homes. Back returns to the choices as they were.
function lastLook(d, homes, { title, text, okLabel, run }) {
  const heading = d.el.querySelector("#dlg-t"), before = heading.textContent;
  const parts = [...d.body.children, ...d.actions.children], was = parts.map((x) => x.hidden);
  for (const x of parts) x.hidden = true;
  heading.textContent = title;
  d.body.insertAdjacentHTML("beforeend", `<div class="look">${text}${pickedList(homes)}</div>`);
  d.actions.insertAdjacentHTML("beforeend", `<button type="button" class="btn plain look">Back</button><button type="button" class="btn filled look">${esc(okLabel)}</button>`);
  const added = [...d.el.querySelectorAll(".look")];
  const [back, go] = d.actions.querySelectorAll(".look");
  back.focus();
  back.onclick = () => {
    for (const x of added) x.remove();
    parts.forEach((x, n) => { x.hidden = was[n]; });
    heading.textContent = before;
    d.actions.querySelector('[data-r="1"]').focus();
  };
  go.onclick = async () => {
    go.disabled = back.disabled = true; go.classList.add("working"); go.innerHTML = `${SPIN}Asking…`;
    // "stay": run has seen to the dialogs itself.
    try { if (await run(homes.map((i) => i.id)) !== "stay") { closeDialog(); refreshAll(); } }
    catch (err) { closeDialog(); toast(err.message); }
  };
}

// restartDialog asks what to restart. With one instance it restarts that
// one; with more it asks which, and restarts them one after another.
function restartDialog(list) {
  const one = list.length === 1;
  const kinds = ["core", "safe_mode"].concat(list.some(canReboot) ? ["host"] : []);
  const row = (k) => `<button class="li click" data-k="${k}"><span class="avatar-ic blue">${ic(RESTART[k].icon)}</span><span class="txt"><span class="t1" style="display:block">${RESTART[k].title}</span><span class="t2" style="display:block">${RESTART[k].text}</span></span><span class="chev">${ic("chevron")}</span></button>`;
  const d = openDialog(one ? `Restart ${esc(list[0].name)}` : "Restart homes", `
    <div class="opts">${kinds.filter((k) => k !== "host").map(row).join("")}${kinds.includes("host") ? `<div class="sechead">Machine</div>${row("host")}` : ""}</div>`, "");
  d.body.classList.add("flush");
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-k]");
    if (b) one ? restartConfirm(list[0], b.dataset.k) : restartPick(list, b.dataset.k);
  });
}

function restartConfirm(i, kind) {
  const r = RESTART[kind];
  const d = openDialog(`${esc(r.ok)} ${esc(i.name)}?`, `${custName(i) ? `<p class="muted" style="margin-top:0">Customer: <b>${esc(custName(i))}</b></p>` : ""}<p style="margin-top:0">${namedHtml(r.confirm)}</p>${i.copying ? `<p class="warn-text">${namedHtml(COPY_CUT)}</p>` : ""}`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">${esc(r.ok)}</button>`);
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    b.disabled = true; b.classList.add("working"); b.innerHTML = SPIN + (kind === "host" ? "Checking…" : "Asking…");
    try {
      await api("POST", `/api/instances/${i.id}/restart`, { kind });
      closeDialog(); toast(`${RESTARTING[kind]} on ${i.name}. ${brandName()} tells you when it is back.`); refreshAll();
    } catch (err) { closeDialog(); toast(err.message); }
  });
}

function restartPick(list, kind) {
  const r = RESTART[kind];
  const ok = (i) => canRestartNow(i) && (kind !== "host" || canReboot(i));
  const why = (i) => !i.online ? "offline" : denies(i, "restart") ? "restarting is switched off in its connector" : i.restarting ? "already restarting" : i.updating ? "updating" : backupRunning(i) ? "busy with a backup" : kind === "host" && !canReboot(i) ? "cannot reboot from Home Assistant" : "";
  const d = openDialog(esc(r.title), `
    <p style="margin-top:0">${namedHtml(r.confirm)} ${brandHtml()} does them <b>one at a time</b>: the next starts when the one before is back, and if one does not come back it stops.</p>
    ${pickHtml(list, ok, (i, can) => can ? (i.copying ? `<span class="t2 warn-text" style="display:block">${namedHtml(COPY_CUT)}</span>` : "") : `<span class="t2" style="display:block">${esc(why(i))}</span>`)}`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1"></button>`);
  const go = d.actions.querySelector('[data-r="1"]');
  let picked = [];
  pickWire(d, list, (homes) => {
    picked = homes;
    const n = homes.length;
    go.disabled = !n || n > MAX_PICK;
    go.textContent = n > MAX_PICK ? `At most ${MAX_PICK} at once` : n ? `${r.ok} ${n}…` : "Tick homes first";
  });
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    const homes = picked;
    lastLook(d, homes, {
      title: `${r.ok} ${pickedWho(homes)}?`,
      text: `<p style="margin-top:0">${namedHtml(r.confirm)}${homes.length > 1 ? ` ${brandHtml()} does them one at a time.` : ""}</p>${homes.some((i) => i.copying) ? `<p class="warn-text">${namedHtml(COPY_CUT)}</p>` : ""}`,
      okLabel: homes.length > 1 ? `${r.ok} ${homes.length} one by one` : `${r.ok} 1`,
      run: async (ids) => {
        await api("POST", "/api/restart", { kind, ids });
        toast(`${RESTARTING[kind]} on ${plural(ids.length, "home")}, one at a time. See Activity for how it went.`);
      },
    });
  });
}

function restartBanner(i) {
  const r = i.restarting;
  if (!r) return "";
  const t = r.queued ? "Waiting to restart…" : `${RESTARTING[r.kind] || "Restarting"}…`;
  const sub = r.queued ? "It restarts when the home before it is back." : `Asked ${esc(whenText(r.since))} · ${brandHtml()} waits until it is running again`;
  return `<div class="state-bar">${busyIcon("restart", r.queued)}<div><div class="t1">${t}</div><div class="muted">${sub}</div>${r.queued ? "" : workBar(i)}</div></div>`;
}

// notRunningBanner: it answers, but Home Assistant is starting, stopping or
// stuck, so what the page shows is from before.
function notRunningBanner(i) {
  if (!i.not_running || i.restarting || !i.status) return "";
  const sub = i.status.not_running ? "Updates, backups and devices show once it is running." : `What you see was read ${esc(whenText(i.status.checked_at))}.`;
  return `<div class="state-bar">${busyIcon("restart")}<div><div class="t1">Home Assistant is not running yet</div><div class="muted">It answers, but is still starting or stopping. ${sub}</div></div></div>`;
}

// ---- backups ----------------------------------------------------------------------

const BACKUP = {
  auto: { title: "Like the automatic backups", text: "Same contents, locations and encryption key as set in Home Assistant." },
  core: { title: "Home Assistant only", text: "Settings and history, without apps and media. Quicker." },
};
const canBackupNow = (i) => can(i, "update") && i.online && !i.not_running && !denies(i, "backup") && i.status && i.status.backup.available && !i.status.backup.busy && !i.backing_up && !i.restarting && !i.updating;
const backupWhy = (i) => !i.online ? "offline" : denies(i, "backup") ? "making backups is switched off in its connector" : i.not_running ? "not running yet" : !i.status || !i.status.backup.available ? "cannot make backups from here" : i.backing_up || i.status.backup.busy ? "already making a backup" : i.restarting ? "restarting" : i.updating ? "updating" : "";
const copiesHint = (i) => i.mode === "docker"
  ? "First allow it on the home: give the connector container HASSFLEET_BACKUP_COPIES=true."
  : "First allow it on the home: turn on Allow backup copies in the HassFleet Connector app's configuration there.";
function keepText(i) {
  const n = (i && i.keep_copies) || (S.settings && S.settings.keep_copies);
  return !n ? "the newest few" : n === 1 ? "only the newest" : `the newest ${n}`;
}
function sizeText(n) {
  if (n >= 1 << 30) return `${(n / (1 << 30)).toFixed(1)} GB`;
  if (n >= 1 << 20) return `${Math.round(n / (1 << 20))} MB`;
  if (n >= 1024) return `${Math.round(n / 1024)} kB`;
  return `${n} bytes`;
}

// noCopyWhy says why no copy in HassFleet can be asked for with a backup of
// these instances, or "". The server refuses it the same way.
function noCopyWhy(sel) {
  if (!sel.length) return "Choose a home first.";
  const names = (l) => l.map((i) => i.name).join(", ");
  const denied = sel.filter((i) => !can(i, "manage") && !i.copy_backups);
  if (denied.length) return `Only someone who manages ${names(denied)} can have ${brandName()} keep a copy of its backups.`;
  const off = sel.filter((i) => !i.copies_allowed);
  if (off.length) return `${sel.length > 1 ? `Copies are not allowed on ${names(off)}. ` : ""}${copiesHint(off[0])}`;
  return "";
}

// backupDialog asks what to back up. With one instance it backs up that one;
// with more it asks which, and backs them up one after another.
function backupDialog(list) {
  if (!list.length) return toast("None of the homes can make backups from here.");
  const one = list.length === 1;
  const ok = (i) => canBackupNow(i);
  const d = openDialog(one ? `Back up ${esc(list[0].name)}` : "Back up homes", `
    ${one && custName(list[0]) ? `<p class="muted" style="margin-top:0">Customer: <b>${esc(custName(list[0]))}</b></p>` : ""}
    ${Object.entries(BACKUP).map(([k, b], n) => `<label class="radio"><input type="radio" name="bk" value="${k}" ${n ? "" : "checked"}><span><span class="t1">${b.title}</span><span class="muted">${b.text}</span></span></label>`).join("")}
    ${one ? "" : `<div class="sub">Homes</div>${pickHtml(list, ok, (i, can) => can ? "" : `<span class="t2" style="display:block">${esc(backupWhy(i))}</span>`)}`}
    <label class="check" ${isCustomer() ? "hidden" : ""}><input type="checkbox" id="bk-copy">Also keep a copy in ${brandHtml()}</label>
    <p class="muted small" id="bk-copy-why" ${isCustomer() ? "hidden" : ""}></p>
    ${one ? "" : `<p class="muted small">${brandHtml()} does them <b>one at a time</b>. If one fails, the next still goes ahead.</p>`}`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Back up</button>`);
  const go = d.actions.querySelector('[data-r="1"]');
  const box = d.body.querySelector("#bk-copy");
  let picked = one ? list : [];
  const copyState = () => {
    const why = noCopyWhy(picked);
    box.disabled = !!why;
    if (why) box.checked = false;
    d.body.querySelector("#bk-copy-why").textContent = why || named("An encrypted backup stays encrypted with the home's backup key: HassFleet cannot open it, so keep that key.");
  };
  copyState();
  if (!one) {
    pickWire(d, list, (homes) => {
      picked = homes;
      const n = homes.length;
      go.disabled = !n || n > MAX_PICK;
      go.textContent = n > MAX_PICK ? `At most ${MAX_PICK} at once` : n ? `Back up ${n}…` : "Tick homes first";
      copyState();
    });
  }
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    const kind = d.body.querySelector("input[name=bk]:checked").value;
    const copy = box.checked;
    if (!one) {
      const homes = picked;
      lastLook(d, homes, {
        title: `Back up ${pickedWho(homes)}?`,
        text: `<p style="margin-top:0">${BACKUP[kind].title}.${copy ? ` A copy of each is kept in ${brandHtml()}.` : ""}${homes.length > 1 ? ` ${brandHtml()} does them one at a time.` : ""}</p>`,
        okLabel: homes.length > 1 ? `Back up ${homes.length} one by one` : "Back up 1",
        run: async (ids) => {
          await api("POST", "/api/backup", { kind, copy, ids });
          toast(`Backing up ${plural(ids.length, "home")}, one at a time. See Activity for how it went.`);
        },
      });
      return;
    }
    b.disabled = true; b.classList.add("working"); b.innerHTML = `${SPIN}Asking…`;
    try {
      await api("POST", `/api/instances/${list[0].id}/backup`, { kind, copy });
      toast(`Making a backup of ${list[0].name}. Activity tells you when it is done.`);
      closeDialog(); refreshAll();
    } catch (err) { closeDialog(); toast(err.message); }
  });
}

function backupBanner(i) {
  const b = i.backing_up;
  if (!b) return "";
  const t = b.queued ? "Waiting to back up…" : i.copying ? "Copying the backup…" : "Making a backup…";
  const sub = b.queued ? "It starts when the home before it is done." : `Started ${esc(whenText(b.since))} · ${esc(BACKUP[b.kind] ? BACKUP[b.kind].title.toLowerCase() : "")}${b.copy && !i.copying ? " · a copy follows" : ""}`;
  return `<div class="state-bar">${busyIcon(i.copying ? "copy" : "store", b.queued)}<div><div class="t1">${t}</div><div class="muted">${sub}</div>${b.queued ? "" : workBar(i)}</div></div>`;
}

// ---- Home Assistant's Marketplace warning ------------------------------------------

// Home Assistant installs nothing from its Marketplace for a user who has not
// accepted this warning. It is Home Assistant's own text (2026.11 and 2026.12,
// see ha.WarningKnown), which its API does not give.
const WARNING = {
  title: "Before you install from the Marketplace",
  intro: "Marketplace items are made by community contributors and are not reviewed by the Home Assistant project. Treat them like plugins for any other software.",
  risksTitle: "Anything you install can",
  risks: ["Access and control everything in Home Assistant", "Connect to the internet", "Share your data with others", "Slow down or crash Home Assistant"],
  mindfulTitle: "So be mindful",
  mindful: ["Read the documentation and understand what the item changes.", "Keep an eye on your system after installing.", "If something goes wrong, uninstall it right away."],
  agree: "I understand the risks and agree",
};

// i.marketplace says what can be done about it, see marketplace.go.
const canAcceptNow = (i) => can(i, "update") && i.marketplace === "accept" && i.online;
const waiting4Warning = (list) => list.filter((i) => can(i, "update") && ["accept", "open", "denied", "connector"].includes(i.marketplace));
const warningButton = (i, cls) => `<button type="button" class="btn ${cls}" data-a="warning" data-id="${esc(i.id)}">Read the warning…</button>`;

// marketNote says on a home's updates that the warning stands in the way.
function marketNote(i) {
  const row = (t1, t2, action = "") => `<div class="li market"><span class="avatar-ic amber">${ic("alert")}</span><div class="txt"><div class="t1">${t1}</div><div class="t2">${t2}</div></div>${action}</div>`;
  const stuck = "Marketplace updates do not install until its warning is accepted";
  switch (i.marketplace) {
    case "accept": return row(stuck, can(i, "update") ? `It counts per user: what you accepted in your own Home Assistant may not count for ${brandHtml()}.` : "Someone who may install updates here can accept it.",
      canAcceptNow(i) ? warningButton(i, "filled") : "");
    case "denied": return row(stuck, "Installing updates, and accepting the warning with it, is switched off in this home's connector.");
    case "open": {
      const base = haURL(i);
      return row(stuck, `${brandHtml()} does not know the warning of Home Assistant ${esc(i.status.version)}, so it cannot be accepted from here. Install these in Home Assistant's own Marketplace, or update ${brandHtml()}.`,
        base ? `<a class="btn outlined" ${outLink(i, `${base}/marketplace`)}>${ic("open", "xs")}Open the Marketplace</a>` : canOpenThrough(i) ? `<button class="btn outlined" data-a="open-through" data-id="${esc(i.id)}">${ic("open", "xs")}Open Home Assistant</button>` : "");
    }
    case "connector": return isCustomer() ? "" : `<p class="muted small market-old">Home Assistant 2026.11 and newer install nothing from their Marketplace until its warning is accepted. Update the ${brandHtml()} Connector on this home to 0.17.1 to see and accept that here.</p>`;
  }
  return "";
}

// warningBanner leads from the Updates page to accepting it on several homes.
function warningBanner(homes) {
  const list = homes.filter(canAcceptNow);
  if (!list.length) return "";
  return `<div class="banner">${ic("alert")}<span class="grow"><b>${plural(list.length, "home")} ${list.length === 1 ? "waits" : "wait"} for Home Assistant's Marketplace warning.</b> Marketplace updates there do not install until it is accepted.</span><button class="btn outlined" data-a="${list.length === 1 ? "warning" : "warning-many"}" data-id="${esc(list[0].id)}">Read the warning…</button></div>`;
}

// warningScope says whom accepting counts for on these homes.
function warningScope(list) {
  const out = [];
  if (list.some((i) => i.mode === "app")) out.push(`With the connector app it is accepted for the Home Assistant user <b>Supervisor</b>. Every add-on that uses Home Assistant through the Supervisor is that same user, so they can all install Marketplace items after this.`);
  if (list.some((i) => i.mode !== "app")) {
    const user = list.length === 1 && list[0].status && list[0].status.user;
    out.push(`${list.some((i) => i.mode === "app") ? "Elsewhere it" : "It"} is accepted for the Home Assistant user ${user ? `<b>${esc(user)}</b>, ` : ""}whose access token ${brandHtml()} uses. That user can then install Marketplace items, also in Home Assistant itself.`);
  }
  out.push("Once anyone has accepted it, automations and scripts can install Marketplace updates too.");
  out.push("We found no way in Home Assistant to take it back. Accepting it in your own Home Assistant is separate.");
  return out;
}

// warningDialog shows Home Assistant's warning and accepts it for one home, or,
// with many, for those that are ticked. Nothing is ticked at the start and it
// is never done without this dialog.
function warningDialog(list, many = false) {
  if (!list.length) return toast("No home waits for the Marketplace warning.");
  const one = !many && list.length === 1;
  const why = (i) => !i.online ? "offline" : i.marketplace === "open" ? `${brandName()} does not know the warning of its Home Assistant` : i.marketplace === "denied" ? "installing updates is switched off in its connector" : i.marketplace === "connector" ? "update its connector first" : "";
  const d = openDialog(esc(WARNING.title), `
    ${one ? `<p class="muted" style="margin-top:0">Home: <b>${esc(list[0].name)}</b>${custName(list[0]) ? ` · Customer: <b>${esc(custName(list[0]))}</b>` : ""}</p>` : ""}
    <div class="ha-warning">
      <p>${esc(WARNING.intro)}</p>
      <p><b>${esc(WARNING.risksTitle)}</b></p><ul>${WARNING.risks.map((x) => `<li>${esc(x)}</li>`).join("")}</ul>
      <p><b>${esc(WARNING.mindfulTitle)}</b></p><ol>${WARNING.mindful.map((x) => `<li>${esc(x)}</li>`).join("")}</ol>
    </div>
    <p class="muted small">Above is Home Assistant's own warning. About accepting it from ${brandHtml()}:</p>
    <ul class="muted small">${warningScope(list).map((x) => `<li>${x}</li>`).join("")}</ul>
    ${one ? "" : `<div class="sub">Homes</div>${pickHtml(list, canAcceptNow, (i, ok) => ok ? "" : `<span class="t2" style="display:block">${esc(why(i))}</span>`)}`}
    <label class="check"><input type="checkbox" id="mw-agree">${esc(WARNING.agree)}</label>`,
    `<button class="btn plain" data-r="0">Go back</button><button class="btn filled" data-r="1" disabled></button>`);
  const go = d.actions.querySelector('[data-r="1"]');
  const agree = d.body.querySelector("#mw-agree");
  let picked = one ? list : [];
  const state = () => {
    const n = picked.length;
    go.disabled = !agree.checked || !n || n > MAX_PICK;
    go.textContent = one ? "Accept" : n > MAX_PICK ? `At most ${MAX_PICK} at once` : n ? `Accept on ${plural(n, "home")}…` : "Tick homes first";
  };
  if (!one) pickWire(d, list, (homes) => { picked = homes; state(); });
  agree.addEventListener("change", state);
  state();
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    if (go.disabled || !agree.checked) return;
    const homes = picked.slice();
    // Several homes are named once more: it cannot be taken back.
    if (!one) return lastLook(d, homes, {
      title: `Accept the warning on ${pickedWho(homes)}?`,
      text: `<p style="margin-top:0">Each of these Home Assistants can then install Marketplace items. We found no way to take that back.</p>`,
      okLabel: `Accept on ${plural(homes.length, "home")}`,
      run: () => acceptWarning(homes),
    });
    go.disabled = true; go.classList.add("working"); go.innerHTML = `${SPIN}Accepting…`;
    await acceptWarning(homes);
  });
}

// acceptWarning sends what was agreed to and says how it went. It sees to the
// dialogs itself, so it tells lastLook to leave them.

async function acceptWarning(homes) {
  try {
    const done = await asked("Accept the warning", "Accept",
      () => api("POST", "/api/marketplace/accept", { ids: homes.map((i) => i.id), agreed: true }),
      "What may be installed there changes with this. Confirm it's you.");
    if (!done) return "stay";
    const { accepted, failed } = done.out;
    closeDialog();
    refreshAll();
    const where = homes.length === 1 ? homes[0].name : plural(accepted.length, "home");
    if (!failed.length) toast(`Accepted on ${where}. You can install the updates now.`);
    else openDialog(accepted.length ? `Accepted on ${plural(accepted.length, "home")}, not on ${failed.length}` : "Not accepted",
      `<ul class="pick-sum">${failed.map((f) => `<li><b>${esc(f.name)}</b>: ${esc(named(f.error))}</li>`).join("")}</ul>`,
      `<button class="btn filled" data-close>Close</button>`);
  } catch (err) { closeDialog(); toast(err.message); }
  return "stay";
}

// ---- health -----------------------------------------------------------------------

const DISK_FULL = 90, BATTERY_LOW = 20;
function diskPct(i) {
  const h = i.status && i.status.host;
  return h && h.disk_total ? Math.min(100, Math.round((h.disk_used / h.disk_total) * 100)) : null;
}
// healthSummary: a short word on disk, devices and batteries, or null when
// HassFleet knows none of them.
function healthSummary(i) {
  const st = i.status;
  if (!st) return null;
  const h = st.health, disk = diskPct(i);
  if (!h && disk === null) return null;
  const parts = [];
  let level = "ok";
  if (disk !== null && disk >= DISK_FULL) { parts.push(`Disk ${disk}%`); level = "bad"; }
  else if (disk !== null && disk >= 80) { parts.push(`Disk ${disk}%`); level = "warn"; }
  const down = h ? h.unavailable.length : 0, low = h ? h.low_battery.length : 0;
  if (down) { parts.push(`${down} device${down === 1 ? "" : "s"}`); if (level === "ok") level = "warn"; }
  if (low) { parts.push(`${low} batter${low === 1 ? "y" : "ies"}`); if (level === "ok") level = "warn"; }
  return { level, text: parts.length ? parts.join(" · ") : "Good" };
}
function meterRow(label, text, pct, warnAt) {
  const lvl = pct >= DISK_FULL ? "high" : warnAt && pct >= warnAt ? "mid" : "";
  return [label, `<span class="${lvl === "high" ? "err-text" : lvl === "mid" ? "warn-text" : ""}">${text}</span><div class="meter ${lvl}"><span style="width:${pct}%"></span></div>`];
}

function healthCard(i) {
  const st = i.status;
  if (!st) return kvCard("Health", []);
  const h = st.health, host = st.host, s = h && h.stats;
  const rows = [];
  if (host && host.disk_total) {
    const pct = diskPct(i);
    rows.push(meterRow("Disk", `${gb(host.disk_used)} of ${gb(host.disk_total)} used (${pct}%)`, pct, 80));
  }
  if (s) {
    const mp = Math.round(s.memory_percent);
    rows.push(meterRow("Memory", `${gb(s.memory_used / 1024)} of ${gb(s.memory_limit / 1024)} used by Home Assistant (${mp}%)`, mp, 80));
    const cp = Math.min(100, Math.round(s.cpu_percent));
    rows.push(meterRow("Processor", `${cp}% used by Home Assistant`, cp, 80));
  }
  const body = rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("");
  let lists = "";
  const old = !h && i.mode !== "direct";
  if (h) {
    const shown = 6;
    const more = (n) => n > shown ? `<div class="empty">and ${n - shown} more</div>` : "";
    if (h.unavailable.length) lists += `<div class="sub">Devices not responding (${h.unavailable.length})</div>` + h.unavailable.slice(0, shown).map((d) =>
      `<div class="li short"><span class="avatar-ic red">${ic("offline")}</span><div class="txt"><div class="t1">${esc(d.name)}</div><div class="t2">${[d.integration, d.since && !d.since.startsWith("0001") ? `for ${spanText(d.since)}` : ""].filter(Boolean).map(esc).join(" · ")}</div></div></div>`).join("") + more(h.unavailable.length);
    if (h.low_battery.length) lists += `<div class="sub">Batteries low (${h.low_battery.length})</div>` + h.low_battery.slice(0, shown).map((b) =>
      `<div class="li short"><span class="avatar-ic ${b.level >= 0 && b.level <= 10 || b.level < 0 ? "red" : ""}">${ic("battery")}</span><div class="txt"><div class="t1">${esc(b.name)}</div><div class="t2">${[b.level >= 0 ? `${b.level}%` : "Low", b.integration].filter(Boolean).map(esc).join(" · ")}</div></div></div>`).join("") + more(h.low_battery.length);
    if (!h.unavailable.length && !h.low_battery.length) lists = `<div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">All devices respond</div><div class="t2">No battery is at ${BATTERY_LOW}% or lower</div></div></div>`;
  }
  let note = "";
  if (isCustomer()) note = "";
  else if (old) note = "Update the HassFleet Connector on this home to 0.9.0 to see devices, batteries and memory use.";
  else if (h && !s && st.supervisor_version) note = "Update the HassFleet Connector app to 0.9.0 and restart it to see memory and processor use.";
  else if (h && !s) note = "Memory and processor use are only shown on Home Assistant OS and Supervised, through the connector app.";
  const foot = isCustomer() ? "" : `<div class="card-actions"><span class="muted">${note ? esc(note) : `Alert at ${DISK_FULL}% disk and ${BATTERY_LOW}% battery`}</span>${isAdmin() ? `<div class="right"><a class="btn plain" href="#/settings/notifications">Notifications</a></div>` : ""}</div>`;
  return `<section class="card"><h2>Health</h2>${body ? `<div class="kv">${body}</div>` : ""}${lists}${!body && !lists ? `<div class="empty">No data yet.</div>` : ""}${foot}</section>`;
}

// ---- log --------------------------------------------------------------------------

// keptOpen marks a folded part so that it stays open when the page is written
// anew.
const keptOpen = (key) => `data-key="${esc(key)}" ${S.open.has(key) ? "open" : ""}`;

function logListHtml(logs) {
  const when = (l) => `${esc(ago(l.time))}${l.count > 1 ? ` · ${l.count}×` : ""}`;
  return `<div class="logs">${logs.map((l) => `
    <div class="log"><div class="lh"><span class="lvl ${/^warn/i.test(l.level) ? "w" : ""}">${esc(l.level)}</span><span class="lg">${esc(l.logger)}</span><span class="cnt">${when(l)}</span></div>
      <div class="msg">${esc(l.message)}</div>
      ${l.source ? `<div class="src">${esc(l.source)}</div>` : ""}
      ${l.exception ? `<details ${keptOpen(`tb:${S.detailId}|${l.logger}|${l.source}|${l.message.slice(0, 80)}`)}><summary>Traceback</summary><pre class="msg">${esc(l.exception)}</pre></details>` : ""}</div>`).join("")}</div>`;
}

function logCard(i) {
  const st = i.status;
  if (!st) return `<section class="card wide"><h2>Log</h2><div class="empty">No data yet.</div></section>`;
  const lg = st.log;
  const base = haURL(i);
  if (!lg) {
    const why = st.not_admin ? "Home Assistant only shows the log to an administrator." : i.mode !== "direct" ? "Update the HassFleet Connector on this home to 0.9.0 to see the log here." : "The log could not be read.";
    return `<section class="card wide"><h2>Log</h2><div class="empty">${esc(why)}</div></section>`;
  }
  const total = lg.errors + lg.warnings;
  const body = total ? `<div class="card-content"><div class="pills"><span class="pill ${lg.errors ? "e" : ""}">Errors ${lg.errors}</span><span class="pill ${lg.warnings ? "w" : ""}">Warnings ${lg.warnings}</span></div>${logListHtml(lg.recent)}</div>`
    : `<div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No warnings or errors</div><div class="t2">Since Home Assistant last started</div></div></div>`;
  return `<section class="card wide"><h2>Log</h2>${body}
    <div class="card-actions"><span class="muted">Since Home Assistant last started</span><div class="right">
      ${total > lg.recent.length ? `<button class="btn plain" data-a="logs" data-id="${esc(i.id)}">Show all ${total}</button>` : ""}
      ${base ? `<a class="btn plain" ${outLink(i, `${base}/config/logs`)}>${ic("open", "xs")}Logs in Home Assistant</a>` : ""}
    </div></div></section>`;
}

async function logDialog(i) {
  const d = openDialog(`Log of ${esc(i.name)}`, `<div class="empty">Loading…</div>`, `<button class="btn plain left" data-r="copy" disabled>${ic("copy", "xs")}Copy</button><button class="btn filled" data-r="0">Close</button>`);
  d.el.querySelector(".dialog").classList.add("wide-dialog");
  let logs = [];
  try {
    logs = await api("GET", `/api/instances/${i.id}/logs`);
    if (!d.el.isConnected) return;
    d.body.innerHTML = logs.length ? logListHtml(logs) : `<p class="muted">No warnings or errors since Home Assistant last started.</p>`;
    d.actions.querySelector("[data-r=copy]").disabled = !logs.length;
  } catch (err) {
    d.body.innerHTML = `<p class="err-text">${esc(err.message)}</p>`;
  }
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "copy") {
      copyText(logs.map((l) => [`${l.level} ${fullText(l.time)}${l.count > 1 ? ` (${l.count}×)` : ""} ${l.logger}${l.source ? ` (${l.source})` : ""}`, l.message, l.exception].filter(Boolean).join("\n")).join("\n\n"));
      return;
    }
    closeDialog();
  });
}

// ---- backups card -----------------------------------------------------------------

// copyCheck says whether a copy can be used, and when HassFleet last looked.
function copyCheck(c) {
  if (c.problem) return `<div class="t2 err-text">Damaged: ${esc(c.problem)}</div>`;
  if (!c.checked_at) return `<div class="t2">Not checked yet</div>`;
  return `<div class="t2 copy-ok">${ic("check", "xs")}Complete, checked ${esc(dayText(c.checked_at))}</div>`;
}

// copiesDropped is how many copies go when each instance keeps a number of
// them. Damaged copies do not count, the newest good automatic one is always
// kept, and a copy that a newer one of the same day replaces goes first, like in
// splitCopies in backup.go.
const SAME_DAY = 20 * 3600 * 1000;
function copiesDropped(copies, keep) {
  let list = copies, replaced = 0;
  for (;;) {
    const { drop, good } = splitByNumber(list, keep);
    const at = good ? replacedCopy(list) : -1;
    if (at < 0) return replaced + drop;
    list = list.filter((_, n) => n !== at);
    replaced++;
  }
}

function replacedCopy(list) {
  const newer = [];
  let auto = false;
  return list.findIndex((c) => {
    const t = Date.parse(c.copied_at);
    if (c.problem || !(t > 0)) return false;
    const newestAuto = !auto && c.automatic;
    auto = auto || newestAuto;
    if (!newestAuto && newer.some((n) => Math.abs(n - t) < SAME_DAY)) return true;
    newer.push(t);
    return false;
  });
}

// splitByNumber counts what goes by number alone, and whether a good one does.
function splitByNumber(copies, keep) {
  let goodDropped = false;
  let good = 0, bad = 0, drop = 0, auto = false;
  for (const c of copies) {
    const newestAuto = !auto && c.automatic && !c.problem;
    auto = auto || newestAuto;
    if (!newestAuto && (good >= keep || (c.problem && bad >= keep))) { drop++; goodDropped = goodDropped || !c.problem; }
    else if (c.problem) bad++;
    else good++;
  }
  return { drop, good: goodDropped };
}

function backupsCard(i) {
  const b = i.status && i.status.backup, copies = i.copies || [];
  // The copies kept here stay in reach when the home cannot be read, such as
  // after HassFleet restarted while it is down: that is when they are needed.
  if (!copies.length) {
    if (!b) return kvCard("Backups", []);
    if (!b.available) return kvCard("Backups", [["Backups", "Not available on this installation"]]);
  }
  const rows = [];
  if (b && b.available) {
    const newest = (b.backups || [])[0];
    rows.push(["Last backup", b.last_backup ? `<span class="${i.backup_overdue ? "err-text" : ""}">${esc(ago(b.last_backup))}${newest ? ` · ${newest.automatic ? "automatic" : "manual"}` : ""}</span>` : `<span class="err-text">None yet</span>`],
      ["In Home Assistant", `${b.count} backup${b.count === 1 ? "" : "s"}${newest && newest.size ? ` · newest ${sizeText(newest.size)}` : ""}`]);
    if (b.busy && !i.backing_up && !i.not_running) rows.push(["Now", "Home Assistant is making a backup"]);
    if (b.last_failed) rows.push(["Last attempt", `<span class="err-text">Failed: ${esc(b.last_failed)}</span>`]);
  } else rows.push(["In Home Assistant", b ? "Not available on this installation" : "Not read yet"]);
  let list = `<div class="sub">Copies in ${brandHtml()} (${copies.length})</div>`;
  if (i.copying) list += `<div class="li short"><span class="avatar-ic blue">${busyIcon("copy")}</span><div class="txt"><div class="t1">Copying a backup…</div><div class="t2">This can take a while for a large backup</div>${bar("", `Copying a backup of ${i.name}`)}</div></div>`;
  list += copies.map((c) => `<div class="li short"><span class="avatar-ic ${c.problem ? "red" : "blue"}">${ic(c.problem ? "alert" : "backup")}</span><div class="txt"><div class="t1">${esc(stamp(c.date))}</div>
      <div class="t2">${c.automatic ? "Automatic" : "Manual"} · ${sizeText(c.size)} · ${c.protected ? "encrypted" : `<span class="warn-text">not encrypted</span>`}</div>${copyCheck(c)}</div>
      ${can(i, "manage") ? `<button class="icon-btn" data-a="copy-download" data-id="${esc(i.id)}" data-copy="${esc(c.id)}" aria-label="Download this copy" title="Download">${ic("download")}</button>` : ""}</div>`).join("");
  if (!copies.length && !i.copying) list += `<div class="empty">${i.copy_backups ? "The next backup is copied here." : isCustomer() ? "None." : `None. ${brandHtml()} can keep copies of new backups, off the home.`}</div>`;
  let toggle = "";
  if (can(i, "manage")) {
    toggle = `<div class="card-content"><div class="switch-row"><button class="switch" role="switch" aria-checked="${!!i.copy_backups}" aria-label="Copy every new backup to ${brandHtml()}" data-a="copy-toggle" data-id="${esc(i.id)}"></button><span>Copy every new backup to ${brandHtml()}</span></div>
      ${i.copy_backups && !i.copies_allowed && i.online ? `<p class="form-warn small" style="margin:8px 0 0">${esc(copiesHint(i))}</p>` : ""}</div>`;
  }
  return `<section class="card"><h2>Backups</h2><div class="kv">${rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("")}</div>${list}${toggle}
    <div class="card-actions"><span class="muted">${i.keep_copies || (isAdmin() && S.settings && S.settings.keep_copies) ? `${brandHtml()} keeps ${keepText(i)}` : ""}</span><div class="right">
      ${can(i, "update") ? `<button class="btn filled" data-a="backup" data-id="${esc(i.id)}" ${canBackupNow(i) ? "" : "disabled"}>${ic("backup", "xs")}Back up now…</button>` : ""}
    </div></div></section>`;
}

// ---- opening Home Assistant through HassFleet ------------------------------------------

// openInfo says whether the caller may open a home through HassFleet now, and
// if not, why: the server's open_blocker, or worked out from open when the
// server does not say.
function openInfo(i) {
  if (i.can_open !== undefined) return { can: !!i.can_open, why: i.can_open ? "" : i.open_blocker || "not_allowed" };
  const o = i.open;
  const why = !o ? "not_allowed" : !o.domain ? "no_domain" : i.mode === "direct" ? "not_connector" : !i.online ? "offline" : !o.allowed ? "owner_off" : !o.on ? "switch_off" : "";
  return { can: !why, why };
}
const canOpenThrough = (i) => openInfo(i).can;

// before tells whether version a is older than b; unknown versions are not.
function before(a, b) {
  const p = (v) => /^\d+\.\d+\.\d+/.test(v || "") ? v.split(".").map((x) => parseInt(x, 10)) : null;
  const x = p(a), y = p(b);
  if (!x || !y) return false;
  for (let n = 0; n < 3; n++) if (x[n] !== y[n]) return x[n] < y[n];
  return false;
}

// openWhy is why a home cannot be opened through HassFleet, and for staff the
// step that fixes it. The step is HTML.
function openWhy(i) {
  const { can: ok, why } = openInfo(i);
  if (ok) return null;
  const name = esc(i.name), staff = !isCustomer();
  const w = (text, step) => ({ code: why, text: named(text), step: staff ? namedHtml(step) : "Ask your IT team if you need it." });
  switch (why) {
    case "no_domain": return w("Opening through HassFleet is not set up yet.", isAdmin() ? `Follow the checklist under <a href="#/settings/remote">Settings › Remote access</a>.` : "An admin has to set it up under Settings › Remote access.");
    case "not_connector": return w("This home is connected directly, so HassFleet cannot open it.", "Connect it with the HassFleet Connector to open it from here.");
    case "owner_off": return w("The connector there does not allow opening.", `${before(i.connector_version, "0.12.0") ? "Update the connector to 0.12.0 first. " : ""}${i.mode === "docker"
      ? `Start the connector on ${name} with <span class="mono">HASSFLEET_ALLOW_OPENING=true</span>.`
      : `Turn on <b>Allow opening from HassFleet</b> in the connector's configuration on ${name}, and restart the connector.`}`);
    case "switch_off": return w("Opening is switched off for this home.", can(i, "manage") ? "Switch it on from the home's page." : "Someone who manages it can switch it on from the home's page.");
    case "offline": return w(waiting(i) ? "It has not connected yet." : "It is offline.", "");
    default: return w("You may not open this home.", "Opening needs manage rights on this home.");
  }
}

// openButton is Open Home Assistant: through HassFleet when the caller may,
// else at the home's own address when one is known, else switched off with
// openWhy next to it.
function openButton(i, cls) {
  const label = `${ic("open", "s")}Open Home Assistant`;
  if (canOpenThrough(i)) return `<button class="btn ${cls}" data-a="open-through" data-id="${esc(i.id)}">${label}</button>`;
  const url = haURL(i);
  if (url) return `<a class="btn ${cls}" ${outLink(i, url)}>${label}</a>`;
  return `<button class="btn ${cls}" disabled>${label}</button>`;
}

// openNote is the line under the button on a home's page.
function openNote(i) {
  const w = openWhy(i);
  if (canOpenThrough(i)) {
    const url = haURL(i);
    return url ? `Opens through ${brandHtml()}. Or use <a ${outLink(i, url)}>its own address</a>, ${whereTo(url)}.` : "";
  }
  const url = haURL(i);
  if (w.code === "switch_off" && can(i, "manage") && !isCustomer()) w.step = `<a href="#" data-a="jump" data-to="open">Switch it on below</a>.`;
  if (url) return `Opens ${whereTo(url)}${can(i, "manage") && w.code !== "not_allowed" && w.code !== "not_connector" ? `, not through ${brandHtml()}. ${esc(w.text)} ${w.step}` : "."}`;
  const set = can(i, "manage") && !isCustomer() ? ` <a href="#" data-a="address" data-id="${esc(i.id)}">Set its own address</a> to open it directly.` : "";
  return `${esc(w.text)} ${w.step}${set}`;
}

async function openThrough(i) {
  // The window opens right at the click, or the browser blocks it.
  const w = window.open("", "_blank");
  if (w) w.opener = null;
  try {
    const { url } = await api("POST", `/api/instances/${encodeURIComponent(i.id)}/open`);
    if (w) w.location.replace(url);
    else openDialog(`Open ${esc(i.name)}`, `<p style="margin:0">Your browser blocked the new window. This link works once, for a minute.</p>`, `<a class="btn filled" href="${esc(url)}" target="_blank" rel="noopener noreferrer">${ic("open", "xs")}Open Home Assistant</a>`);
    setTimeout(() => refreshAll(true), 3000);
  } catch (err) { if (w) w.close(); toast(err.message); refreshAll(true); }
}

function openCard(i) {
  const o = i.open, name = esc(i.name);
  if (!o) return "";
  const card = (body, foot) => `<section class="card"><h2>Open through ${brandHtml()}</h2>${body}${foot || ""}</section>`;
  const why = (icon, title, text) => `<div class="li short" style="align-items:flex-start"><span class="avatar-ic">${ic(icon)}</span><div class="txt"><div class="t1">${title}</div><div class="t2">${text}</div></div></div>`;
  if (!o.domain) return card(why("lan", "No domain yet", isAdmin() ? `Set the domain for homes under <a href="#/settings/remote">Settings › Remote access</a> first. A checklist there shows what else it needs.` : "An admin has to set the domain for homes first, under Settings › Remote access."));
  if (i.mode === "direct") return card(why("lan", "Needs the connector", `${name} is connected directly. ${brandHtml()} opens homes over the connector only.`));
  if (!i.online && !o.on) return card(why("offline", waiting(i) ? `${name} has not connected yet` : `${name} is offline`, `${brandHtml()} knows whether opening is allowed when the connector ${waiting(i) ? "connects" : "is back"}.`));
  if (i.online && !o.allowed) {
    const how = i.mode === "docker" ? `Start the connector on ${name} with <span class="mono">HASSFLEET_ALLOW_OPENING=true</span>.` : `Turn on <b>Allow opening from HassFleet</b> in the connector's configuration on ${name}, and restart the connector.`;
    return card(why("lan", "Not allowed on this home", `${before(i.connector_version, "0.12.0") ? "Update the connector to 0.12.0 first. " : ""}${how} ${brandHtml()} cannot turn it on itself.`));
  }
  const g = S.groups.find((x) => x.id === i.group);
  const theirs = g && g.allow_open ? `, and ${esc(g.name)}'s people` : "";
  const sw = `<div class="card-content"><div class="switch-row"><button class="switch" role="switch" aria-checked="${o.on}" aria-label="Open ${name} through ${brandHtml()}" data-a="open-toggle" data-id="${esc(i.id)}"></button><span>Open ${name} through ${brandHtml()}</span></div>
    ${o.on ? "" : `<p class="muted" style="margin:12px 0 0">People who may manage ${name}${theirs} can then open its Home Assistant from here, also from outside. They still sign in to Home Assistant itself.</p>`}</div>`;
  if (!o.on) return card(sw);
  const at = (t) => { const d = new Date(t), hm = d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" }); return d.toDateString() === new Date().toDateString() ? hm : `${dayShort(d)}, ${hm}`; };
  const rows = [
    ["Allowed by", o.allowed ? `The connector on ${name}${o.since ? ` <span class="muted">· on since ${dayShort(new Date(o.since))}</span>` : ""}` : `<span class="muted">Not known while ${name} is offline</span>`],
    ["Address", `<span class="mono">${esc(String(o.address || "").replace(/^https?:\/\//, ""))}</span>`],
    ["Who", `People who may manage ${name}${theirs}`],
    ["Open now", (o.now || []).length ? o.now.map((n) => `<div>${n.name === S.me.user.username ? "You" : esc(n.name)} · since ${at(n.since)}</div>`).join("") : "Nobody"],
  ];
  return card(sw + `<div class="kv">${rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("")}</div>`,
    `<div class="card-actions"><span class="muted">You still sign in to Home Assistant itself</span><div class="right">${(o.now || []).length ? `<button class="btn plain" data-a="open-close" data-id="${esc(i.id)}">Close all</button>` : ""}<button class="btn filled" data-a="open-through" data-id="${esc(i.id)}" ${canOpenThrough(i) ? "" : "disabled"}>${ic("open", "xs")}Open</button></div></div>`);
}

function openHA(i) {
  const u = haURL(i);
  if (!u) return;
  const why = askBefore(i, u, "address");
  if (why) leave(i, u, "address", why);
  else window.open(u, "_blank", "noopener");
}

// whereTo says where a home's own address leads, with what is strange about it.
function whereTo(u) {
  const odd = linkOdd(u);
  return `<span class="mono">${esc(destOf(u))}</span>${odd ? ` <span class="warn-text">${esc(odd)}</span>` : ""}`;
}

// loadRouteData fetches what the current page shows beyond the instances.
async function loadRouteData() {
  const r = route();
  if (r === "settings") await loadSettings();
  if (r === "settings" && S.settingsTab === "people") await loadUsers();
  if (r === "settings" && S.settingsTab === "notifications") await loadNotify();
  if (r === "settings" && S.settingsTab === "sso") await loadSSO();
  if (r === "settings" && S.settingsTab === "branding") await loadBranding();
  if (r === "customer" && isAdmin()) [S.notify] = await Promise.all([api("GET", "/api/notify").catch(() => S.notify), loadUsers()]);
  if (wantsEvents()) await loadEvents();
  if (r === "instance" && S.instances.some((i) => i.id === S.detailId)) await loadHistory(S.detailId);
  if (r === "instance" && isAdmin() && !S.settings) S.settings = await api("GET", "/api/settings").catch(() => null);
}
// loadEvents keeps what was read before when HassFleet does not answer.
async function loadEvents(poll = false) {
  try { S.events = await api("GET", "/api/events", undefined, poll); S.eventsFailed = false; }
  catch (_) { S.eventsFailed = true; }
}
// noEvents is what an empty list of events says: nothing, or that it is unknown.
const noEvents = (text) => S.eventsFailed ? `Could not load what happened. ${brandHtml()} tries again by itself.` : text;
// wantsEvents: the page shows what happened.
function wantsEvents() {
  const r = route();
  return r === "activity" || r === "instance" || r === "customer" || (r === "fleet" && isCustomer());
}

async function loadMe() { S.me = await api("GET", "/api/state"); applyBrand(); }
async function loadInstances(poll = false) {
  const [list, groups] = await Promise.all([api("GET", "/api/instances", undefined, poll), api("GET", "/api/groups", undefined, poll)]);
  const was = new Map(S.instances.map((i) => [i.id, i]));
  [S.instances, S.groups] = [list, groups];
  if (S.cust !== "none" && !S.groups.some((g) => g.id === S.cust)) S.cust = ""; // removed meanwhile
  // HassFleet's own words about a home, under the install's name.
  for (const i of S.instances) {
    if (i.last_error) i.last_error = named(i.last_error);
    for (const c of i.copies || []) if (c.problem) c.problem = named(c.problem);
  }
  followWork(was);
  S.loadedAt = new Date();
  setDown(false);
}

// ---- top level render -----------------------------------------------------

function render() {
  const me = S.me;
  if (!me) return;
  closeMenu();
  // Then the server tells nothing else, so this comes first.
  if (me.https_required) return renderNeedsHTTPS();
  if (!me.has_admin) return renderSetup(1);
  if (me.auth_state === "enroll") return renderEnroll(!me.setup_done);
  if (me.auth_state === "mfa") return renderMFA();
  if (route() === "invite") return renderInvite(S.inviteToken);
  if (!me.logged_in) { const error = S.loginError || ""; S.loginError = ""; return renderLogin(error); }
  if (!me.setup_done) return renderSetup(Math.min((me.setup_step || 1) + 2, 4));
  renderShell();
}

function renderNeedsHTTPS() {
  signedOut(`<h1>HTTPS needed</h1><p class="lead">This dashboard only works over HTTPS. Open it at its https:// address.</p>
    <p class="muted small">Locked out? Whoever runs the server can set <span class="mono">HASSFLEET_REQUIRE_HTTPS=false</span> and restart it.</p>`);
}

// insecureNote warns where the browser says the connection is not safe.
const insecureNote = () => window.isSecureContext ? "" : `<div class="banner">${ic("alert")}<span class="grow">This connection is not encrypted. Others on the network could read your password. Use the https:// address if there is one.</span></div>`;

// proxyNote tells an admin that the reverse proxy is not set up right.
function proxyNote() {
  if (!isAdmin()) return "";
  if (S.me.untrusted_proxy) return `<div class="banner">${ic("info")}<span class="grow">Requests arrive through <span class="mono">${esc(S.me.untrusted_proxy)}</span>, which is not a listed proxy, so everyone who comes through it counts as one address. If it is your reverse proxy, add it to <span class="mono">HASSFLEET_TRUSTED_PROXIES</span>.</span></div>`;
  if (location.protocol === "https:" && S.me.secure === false) return `<div class="banner">${ic("info")}<span class="grow">Your reverse proxy does not say that people reach it over HTTPS. Have it send <span class="mono">X-Forwarded-Proto: https</span>.</span></div>`;
  return "";
}

// ---- login ----------------------------------------------------------------

function passkeysAvailable() {
  return !!(window.PublicKeyCredential && window.isSecureContext && !/^[\d.]+$|:/.test(location.hostname));
}

// Every screen before the dashboard has one layout: the brand and the
// install's words on the left (a band on top on a phone), what is asked on the
// right.
function signedOut(content, wide = false) {
  const b = brand();
  app().innerHTML = `<div class="signin">
    <header class="signin-side">
      <div class="signin-brand">${brandMark()}</div>
      <div class="signin-words">${b.headline ? `<p class="signin-headline">${esc(b.headline)}</p><p>${esc(b.welcome)}</p>` : ""}</div>
      <div class="signin-foot">© ${brandHtml()}</div>
      <div class="signin-art" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M2 11 12 3l10 8v11H2z"/></svg></div>
    </header>
    <main class="signin-main"><div class="signin-box${wide ? " wide" : ""}">${insecureNote()}${content}${b.support ? signinHelp(b.support) : ""}</div></main>
  </div>`;
  placeToast();
}
function signinHelp(c) {
  const links = [c.phone ? `<a href="${esc(telHref(c.phone))}">${esc(c.phone)}</a>` : "",
    c.email ? `<a href="${esc(mailHref(c.email))}">${esc(c.email)}</a>` : ""].filter(Boolean).join(" · ");
  return `<p class="signin-help">Need a hand?${c.name ? ` ${esc(c.name)}` : ""}${links ? `${c.name ? "<br>" : " "}${links}` : ""}</p>`;
}
const telHref = (phone) => "tel:" + String(phone).replace(/^(\+[^(]*)\(0\)/, "$1").replace(/[^+\d]/g, "");
const mailHref = (email) => "mailto:" + encodeURIComponent(email).replace(/%40/g, "@");
// formScreen is a screen with one form: its buttons one below the other.
function formScreen(id, title, body, actions) {
  signedOut(`<form id="${id}" autocomplete="on"><h1>${title}</h1>${body}<div class="signin-stack">${actions}</div></form>`);
}

async function afterSignIn() {
  await loadMe();
  if (S.me.logged_in && S.me.setup_done) {
    await loadInstances();
    await loadRouteData();
  }
  render();
  if (S.me.logged_in && S.me.setup_done) showWhatsNew();
}

async function signOutPending() {
  await api("POST", "/api/logout").catch(() => {});
  await loadMe();
  render();
}

function renderLogin(error = "") {
  const was = $("#lu") ? $("#lu").value : "";
  const sso = S.me.sso && S.me.sso.enabled;
  formScreen("login-form", "Sign in", `
      <p class="lead">Welcome back.</p>
      ${error ? `<p class="form-error" role="alert">${esc(error)}</p>` : ""}
      ${sso ? `<div class="sso-first"><a class="btn filled block" href="/api/sso/start?purpose=login">${ic("key", "s")}Sign in with ${esc(ssoLabel())}</a><div class="or">or use your account</div></div>` : ""}
      <div class="field"><label for="lu">Username</label><input id="lu" autocomplete="username" value="${esc(was)}" required></div>
      <div class="field"><label for="lp">Password</label><input id="lp" type="password" autocomplete="current-password" required></div>`,
    `<button class="btn ${sso ? "outlined second" : "filled"}" type="submit">Log in</button>
     ${passkeysAvailable() ? `<button class="btn outlined" type="button" id="pk-login">${ic("key", "s")}Sign in with a passkey</button>` : ""}`);
  if (was) $("#lp").focus();
  else if (!sso) $("#lu").focus();
  $("#login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      await api("POST", "/api/login", { username: $("#lu").value.trim(), password: $("#lp").value });
      await afterSignIn();
    } catch (err) { renderLogin(err.message); }
  });
  const pk = $("#pk-login");
  if (pk) pk.onclick = async () => {
    try {
      const begin = await api("POST", "/api/login/passkey/begin");
      const cred = await navigator.credentials.get({ publicKey: requestOptions(begin.options.publicKey) });
      await api("POST", `/api/login/passkey/finish?token=${encodeURIComponent(begin.token)}`, assertionJSON(cred));
      await afterSignIn();
    } catch (err) { if (err.name !== "NotAllowedError") renderLogin(err.message); }
  };
}

function renderMFA(error = "", recovery = false) {
  formScreen("mfa-form", "Two-factor sign-in", `
      <p class="lead">${recovery ? "Enter one of your recovery codes. Each code works once." : `Open your authenticator app and enter the 6-digit code for ${brandHtml()}.`}</p>
      ${error ? `<p class="form-error" role="alert">${esc(error)}</p>` : ""}
      <div class="field"><label for="mc">${recovery ? "Recovery code" : "Code"}</label>
        <input id="mc" ${recovery ? `autocomplete="off" placeholder="xxxx-xxxx"` : `inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456"`} spellcheck="false" required></div>`,
    `<button class="btn filled" type="submit">Verify</button>
     <button class="btn outlined" type="button" id="mfa-switch">${recovery ? "Use the authenticator app" : "Use a recovery code"}</button>
     <button class="btn plain" type="button" id="mfa-cancel">Cancel</button>`);
  $("#mc").focus();
  $("#mfa-switch").onclick = () => renderMFA("", !recovery);
  $("#mfa-cancel").onclick = signOutPending;
  $("#mfa-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      const r = await api("POST", "/api/login/mfa", { code: $("#mc").value.trim() });
      if (r.recovery_left !== undefined) toast(`Recovery code used. ${r.recovery_left} left${r.recovery_left < 3 ? "; make new ones in Settings" : ""}.`);
      await afterSignIn();
    } catch (err) {
      await loadMe().catch(() => {});
      if (S.me.auth_state !== "mfa") return renderLogin("Too many wrong codes. Log in again.");
      renderMFA(err.message, recovery);
    }
  });
}

// Sets up the authenticator app: during first-run setup, or at the first
// login after upgrading from a version without two-factor sign-in.
async function renderEnroll(inSetup) {
  let t;
  try { t = await api("POST", "/api/2fa/begin", {}); }
  catch (_) { await loadMe().catch(() => {}); return render(); }
  const body = `
    <p class="muted" style="margin-top:0">${brandHtml()} can update every Home Assistant you manage, so a password alone is not enough. Use an authenticator app such as Google Authenticator, Microsoft Authenticator, 1Password, Bitwarden or Aegis.</p>
    <ol class="steps">
      <li><div>Scan this QR code with the app.
        <div class="qr"><img src="${esc(t.qr)}" alt="QR code for the authenticator app" width="180" height="180"></div>
        <div class="muted" style="font-size:14px">Can't scan? Enter this key: <span class="mono" id="tsecret">${esc(t.secret.replace(/(.{4})/g, "$1 ").trim())}</span>
          <button class="icon-btn sm" type="button" data-copy-secret aria-label="Copy key">${ic("copy", "s")}</button></div></div></li>
      <li><div>Enter the 6-digit code the app shows.
        <div class="field" style="margin-top:8px"><label for="ec">Code</label><input id="ec" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456" required></div>
        <p class="form-error" id="ec-err" hidden></p></div></li>
    </ol>`;
  const title = "Secure your account";
  if (inSetup) {
    setupFrame(2, title, `<form id="enroll-form">${body}</form>`,
      `<span>Step 2 of 5</span><div class="right"><button class="btn filled" type="submit" form="enroll-form">Verify</button></div>`);
  } else {
    formScreen("enroll-form", title, body,
      `<button class="btn filled" type="submit">Verify</button><button class="btn plain" type="button" id="en-cancel">Log out</button>`);
    $("#en-cancel").onclick = signOutPending;
  }
  $("#ec").focus();
  $("[data-copy-secret]").onclick = () => copyText(t.secret, $("#tsecret"));
  $("#enroll-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      const r = await api("POST", "/api/2fa/confirm", { code: $("#ec").value.trim() });
      showRecoveryCodes(r.recovery_codes, inSetup);
    } catch (err) {
      const box = $("#ec-err");
      box.textContent = err.message; box.hidden = false;
    }
  });
}

function recoveryBlock(codes) {
  return `<div class="recovery mono" id="rcodes">${codes.map((c) => `<span>${esc(c)}</span>`).join("")}</div>
    <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px">
      <button class="btn outlined" type="button" data-rc="copy">${ic("copy", "xs")}Copy</button>
      <button class="btn outlined" type="button" data-rc="download">${ic("download", "xs")}Download</button>
    </div>`;
}

function wireRecovery(root, codes) {
  root.querySelector("[data-rc=copy]").onclick = () => copyText(codes.join("\n"), root.querySelector("#rcodes"));
  root.querySelector("[data-rc=download]").onclick = () => {
    const blob = new Blob([`${brandName()} recovery codes (${location.host})\nEach code works once.\n\n${codes.join("\n")}\n`], { type: "text/plain" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob); a.download = `${fileName(brandName())}-recovery-codes.txt`; a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  };
}

function showRecoveryCodes(codes, inSetup) {
  const body = `
    <p class="muted" style="margin-top:0">If you lose your phone, these codes let you sign in. Each works once. Store them somewhere safe, such as your password manager.</p>
    ${recoveryBlock(codes)}
    <label class="check" style="margin-top:16px"><input type="checkbox" id="rc-ok"> I have saved these codes</label>`;
  const next = `<button class="btn filled" type="button" id="rc-next" disabled>Continue</button>`;
  if (inSetup) setupFrame(2, "Save your recovery codes", body, `<span>Step 2 of 5</span><div class="right">${next}</div>`);
  else formScreen("rc-form", "Save your recovery codes", body, next);
  wireRecovery(app(), codes);
  $("#rc-ok").onchange = (e) => { $("#rc-next").disabled = !e.target.checked; };
  $("#rc-next").onclick = () => afterSignIn();
}

// ---- guided setup -----------------------------------------------------------

function setupFrame(step, title, body, actions) {
  signedOut(`<div class="stepper" aria-label="Step ${step} of 5">${[1, 2, 3, 4, 5].map((n) => `<span class="${n <= step ? "on" : ""}"></span>`).join("")}</div>
    <h1>${title}</h1>${body}
    <div class="signin-actions">${actions}</div>`, true);
}

function renderSetup(step, skipped = false) {
  if (step === 1) {
    setupFrame(1, `Welcome to ${brandHtml()}`,
      `<p class="muted">${brandHtml()} shows every Home Assistant you look after on one screen: updates, Repairs and backups, with an Update button. This takes about two minutes.</p>
       <p style="margin:16px 0 12px;font-weight:500">First, create the admin account for this dashboard.</p>
       <p class="form-error" id="s-err" role="alert" hidden></p>
       <div class="field"><label for="sc">Setup code</label><input id="sc" data-bwignore autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX" style="text-transform:uppercase">
         <span class="hint">Shown in the ${brandHtml()} log: the app's <b>Log</b> tab in Home Assistant, or <span class="mono">docker logs hassfleet</span>. It proves you run this server.</span></div>
       <div class="field"><label for="su">Username</label><input id="su" autocomplete="username"></div>
       <div class="field"><label for="sp">Password</label><input id="sp" type="password" autocomplete="new-password"><span class="hint">At least 10 characters.</span></div>
       <div class="field"><label for="sp2">Repeat password</label><input id="sp2" type="password" autocomplete="new-password"></div>`,
      `<span>Step 1 of 5</span><div class="right"><button class="btn plain" id="s-restore">Restore a backup</button><button class="btn filled" id="s-next">Create account</button></div>`);
    $("#sc").focus();
    $("#s-restore").onclick = () => renderRestore($("#sc").value.trim());
    const fail = (msg) => { const box = $("#s-err"); box.textContent = msg; box.hidden = false; box.scrollIntoView({ block: "nearest" }); };
    $("#s-next").onclick = async () => {
      const c = $("#sc").value.trim(), u = $("#su").value.trim(), p = $("#sp").value, p2 = $("#sp2").value;
      if (p !== p2) return fail("The passwords do not match.");
      try {
        await api("POST", "/api/setup/admin", { setup_code: c, username: u, password: p });
        await loadMe();
        render();
      } catch (err) { fail(err.message); }
    };
    ["#sc", "#su", "#sp", "#sp2"].forEach((id) => { $(id).onkeydown = (e) => { if (e.key === "Enter") $("#s-next").click(); }; });
    return;
  }

  if (step === 3) {
    const port = S.me.control_port || "7443";
    // Opened over HTTPS: connectors can come the same way.
    const suggested = S.me.public_address || (location.protocol === "https:" ? `https://${location.host}` : `${location.hostname}:${port}`);
    setupFrame(3, `Where can connectors reach ${brandHtml()}?`,
      `<p class="muted">Each Home Assistant runs a small connector that connects <b>out</b> to ${brandHtml()}, so your homes need no port forwarding. Only ${brandHtml()} must be reachable.</p>
       <ul class="muted" style="padding-left:20px">
         <li>Through your web proxy (HTTPS): enter <span class="mono">https://</span> and the dashboard's name. No other port is needed. Tell ${brandHtml()} the proxy's address too (HASSFLEET_TRUSTED_PROXIES).</li>
         <li>All homes on this network: use this machine's IP or name.</li>
         <li>Without a proxy, homes elsewhere: use a public name (or Tailscale name) and forward TCP ${esc(port)} to this machine.</li>
       </ul>
       <p class="form-error" id="sa-err" role="alert" hidden></p>
       <div class="field"><label for="sa">Domain or IP address for connectors</label><input id="sa" autocomplete="off" data-bwignore value="${esc(suggested)}" placeholder="https://hassfleet.example.com or 192.168.1.20" spellcheck="false"><span class="hint">Without https://, port ${esc(port)} is added when you leave it out. You can also change this on the next step or in Settings.</span></div>
       <p class="form-warn" id="sa-warn" ${isLoopback(suggested) ? "" : "hidden"}>"localhost" only works for a connector on this same machine. Use this machine's IP address or a domain name.</p>
       <p class="muted" style="font-size:14px">Certificate fingerprint (connectors check this): <span class="mono">${esc(S.me.fingerprint || "")}</span></p>`,
      `<span>Step 3 of 5</span><div class="right"><button class="btn filled" id="s-next">Next</button></div>`);
    $("#sa").oninput = () => { $("#sa-warn").hidden = !isLoopback($("#sa").value); };
    $("#sa").select();
    $("#s-next").onclick = async () => {
      try {
        await api("POST", "/api/setup/address", { public_address: $("#sa").value });
        await loadMe();
        renderSetup(4);
      } catch (err) {
        const box = $("#sa-err");
        box.textContent = err.message; box.hidden = false; box.scrollIntoView({ block: "nearest" });
        $("#sa").focus();
      }
    };
    $("#sa").onkeydown = (e) => { if (e.key === "Enter") $("#s-next").click(); };
    return;
  }

  if (step === 4) {
    setupFrame(4, "Add your first home", `<div id="wiz"></div>`,
      `<span>Step 4 of 5</span><div class="right" id="wiz-actions"></div>`);
    startWizard({
      mount: $("#wiz"), actions: $("#wiz-actions"), inSetup: true,
      onDone: () => renderSetup(5),
      onSkip: () => renderSetup(5, true),
    });
    return;
  }

  // step 5
  setupFrame(5, "You're all set",
    `<p class="muted">${skipped ? "You can add homes any time with <b>Add a home</b> on the Overview." : `${brandHtml()} checks your homes every two minutes. Updates and Repairs show up on the Overview.`}</p>
     <p class="muted">Tip: open ${brandHtml()} through your reverse proxy (for example Zoraxy) with HTTPS when you use it outside your home.</p>`,
    `<span>Step 5 of 5</span><div class="right"><button class="btn filled" id="s-next">Open dashboard</button></div>`);
  $("#s-next").onclick = async () => {
    await api("POST", "/api/setup/finish");
    await loadMe();
    await loadInstances();
    location.hash = "#/fleet";
    render();
  };
}

// renderRestore replaces the setup with a backup of another HassFleet.
function renderRestore(code = "") {
  formScreen("rs-form", "Restore a backup", `
      <p class="lead">This ${brandHtml()} takes over from the one the backup was made of: its homes, people, settings and keys. Switch the old one off first.</p>
      <p class="form-error" id="rs-err" role="alert" hidden></p>
      <div class="field"><label for="rc">Setup code</label><input id="rc" data-bwignore autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX" style="text-transform:uppercase" value="${esc(code)}" required>
        <span class="hint">Shown in the ${brandHtml()} log: the app's <b>Log</b> tab in Home Assistant, or <span class="mono">docker logs hassfleet</span>.</span></div>
      <div class="field"><label for="rf">Backup file</label><input id="rf" type="file" accept=".hfbackup" required><span class="hint">Downloaded under Settings › Backups; its name ends in <span class="mono">.hfbackup</span>.</span></div>
      <div class="field"><label for="rp">Password of the backup</label><input id="rp" type="password" autocomplete="off" required></div>`,
    `<button class="btn filled" type="submit" id="rs-ok">Restore</button><button class="btn plain" type="button" id="rs-back">Back</button>`);
  $(code ? "#rf" : "#rc").focus();
  $("#rs-back").onclick = () => renderSetup(1);
  $("#rs-form").onsubmit = async (e) => {
    e.preventDefault();
    const btn = $("#rs-ok"), error = $("#rs-err");
    btn.disabled = true;
    error.hidden = true;
    try {
      const res = await fetch("/api/setup/restore", {
        method: "POST", credentials: "same-origin",
        headers: { "X-HassFleet": "1", "X-Setup-Code": $("#rc").value.trim(), "Content-Type": "application/json" },
        body: JSON.stringify({ password: $("#rp").value, file: await fileBase64($("#rf").files[0]) }),
      });
      const out = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(sentence(out.error || `Request failed (${res.status})`));
      await loadMe().catch(() => {}); // the backup's own branding is in use now
      renderRestored(out);
    } catch (err) {
      error.textContent = err.message;
      error.hidden = false;
      btn.disabled = false;
    }
  };
}

function fileBase64(file) {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(r.result.slice(r.result.indexOf(",") + 1));
    r.onerror = () => reject(new Error("The file could not be read."));
    r.readAsDataURL(file);
  });
}

function renderRestored(out) {
  const n = (count, one, many) => `${count} ${count === 1 ? one : many}`;
  signedOut(`<h1>Restored</h1>
    <p class="lead">${n(out.instances, "home", "homes")}, ${n(out.people, "account", "accounts")} and your settings are back, as they were on ${esc(fullText(out.created))}. Log in with your own account from before.</p>
    ${out.connectors ? `<p class="muted">${out.connectors === 1 ? "The connector connects by itself" : "The connectors connect by themselves"} when <span class="mono">${esc(out.public_address)}</span> leads to this machine. If the address changed, point its name or port forwarding here.</p>` : ""}
    <div class="signin-stack"><button class="btn filled" id="rs-login">Log in</button></div>`);
  $("#rs-login").onclick = async () => { await loadMe(); render(); };
}

// ---- add instance wizard (always guided) --------------------------------------

let wizardTimer = null;
function stopWizardTimer() { if (wizardTimer) { clearInterval(wizardTimer); wizardTimer = null; } }

/**
 * Renders the guided "add instance" flow into opts.mount, with its buttons in
 * opts.actions. Used both inside setup and inside a dialog.
 * opts.reconnect = instance: skip naming and issue a new connection key.
 */
function startWizard(opts) {
  const W = { step: "type", name: "", mode: "app", id: null, key: "", error: "", startedAt: Date.now(), inst: null,
    group: opts.group || (isAdmin() ? "" : ((S.groups.find((g) => g.access === "manage") || {}).id || "")) };
  stopWizardTimer();

  const set = (html, actions) => { opts.mount.innerHTML = html; opts.actions.innerHTML = actions; };

  let cancelled = false;
  async function cancel() {
    if (cancelled) return;
    cancelled = true;
    stopWizardTimer();
    // A key that was never used is cleaned up so it cannot be used later.
    if (W.id && !opts.reconnect) {
      const inst = await api("GET", `/api/instances/${W.id}`).catch(() => null);
      if (inst && !inst.enrolled) await api("DELETE", `/api/instances/${W.id}`).catch(() => {});
    }
    opts.onCancel && opts.onCancel();
  }

  function typeStep() {
    const choice = (v, title, tag, text, icon) => `
      <label class="choice"><input type="radio" name="mode" value="${v}" ${W.mode === v ? "checked" : ""}>
        <div><div class="t1">${title}${tag ? `<span class="tag">${tag}</span>` : ""}</div><div class="t2">${text}</div></div></label>`;
    set(`
      ${W.error ? `<p class="form-error">${esc(W.error)}</p>` : ""}
      <div class="field"><label for="wn">Name</label><input id="wn" autocomplete="off" data-bwignore maxlength="60" placeholder="e.g. Home, Parents, Holiday house" value="${esc(W.name)}"></div>
      ${!opts.reconnect && (S.groups.length || !isAdmin()) ? `<div class="field"><label for="wg">Customer</label><select id="wg" class="select">
        ${isAdmin() ? `<option value="">No customer</option>` : ""}${S.groups.filter((g) => isAdmin() || g.access === "manage").map((g) => `<option value="${esc(g.id)}" ${W.group === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select></div>` : ""}
      <p style="margin:0 0 8px;font-weight:700">How does ${brandHtml()} reach this home?</p>
      <div class="choices">
        ${choice("app", "Home Assistant app", "Recommended", "For Home Assistant OS and Supervised. Install the HassFleet Connector app; no token needed, no port forwarding.")}
        ${choice("docker", "Docker container", "", "For Home Assistant Container. Run the connector next to it with a long-lived access token.")}
        ${choice("direct", "Direct connection", "", `No connector. ${brandHtml()} connects to a URL you give (local or Nabu Casa) with a long-lived token. The URL must be reachable from here.`)}
      </div>`,
      `${opts.inSetup ? `<button class="btn plain" data-w="skip">Skip for now</button>` : `<button class="btn plain" data-w="cancel">Cancel</button>`}
       <button class="btn filled" data-w="next">Next</button>`);
    $("#wn", opts.mount).focus();
  }

  function waitingRow() {
    if (W.inst && W.inst.online && W.inst.status) {
      return `<div class="waiting ok">${ic("ok")}<div><b>${esc(W.name)} is connected.</b> <span class="muted">Home Assistant ${esc(W.inst.status.version)}</span></div></div>`;
    }
    if (W.inst && W.inst.online) {
      return `<div class="waiting"><div class="spinner"></div><div>Connected. Reading the first status…</div></div>`;
    }
    return `<div class="waiting"><div class="spinner"></div><div>Waiting for <b>${esc(W.name)}</b> to connect… <span class="muted">This updates by itself.</span></div></div>`;
  }

  function addressRow() {
    const addr = (S.me && S.me.public_address) || "";
    const sure = W.askConfirm && !(S.security && S.security.sso && S.security.sso.has_password === false);
    if (W.editAddr) {
      return `<div class="addr-row editing">
        <div class="field" style="flex:1;margin:0"><label for="wa">Domain or IP address for connectors</label><input id="wa" autocomplete="off" data-bwignore value="${esc(W.editAddr && W.addrValue != null ? W.addrValue : addr)}" placeholder="https://hassfleet.example.com" spellcheck="false">
        <span class="hint">https:// goes through your web proxy. Without it, homes elsewhere need TCP ${esc((S.me && S.me.control_port) || "7443")} forwarded to this machine. Saving makes a new key.</span></div>
        ${sure ? `<div class="field" style="flex:1 1 100%;margin:0"><label for="wap">Password</label><input id="wap" type="password" autocomplete="current-password"></div>
        <div class="field" style="flex:1 1 100%;margin:0"><label for="wac">Code from your authenticator app</label><input id="wac" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>` : ""}
        <div class="addr-btns"><button class="btn plain" data-w="addr-cancel">Cancel</button><button class="btn filled" data-w="addr-save">Save</button></div>
      </div>${W.addrError ? `<p class="form-error">${esc(W.addrError)}</p>` : ""}`;
    }
    return `<div class="addr-row"><div style="flex:1">The connector connects to <span class="mono"><b>${esc(addr)}</b></span>
      ${isLoopback(addr) ? `<div class="form-warn" style="margin:4px 0 0">"localhost" only works for a connector on this same machine.</div>` : ""}</div>
      <button class="btn plain" data-w="addr-edit">Change</button></div>`;
  }

  function connectStep() {
    const keyBox = `<div class="copybox"><span class="mono" id="wkey">${esc(W.key)}</span><button class="icon-btn sm" data-w="copy" aria-label="Copy connection key">${ic("copy", "s")}</button></div>`;
    let steps;
    if (W.mode === "app") {
      steps = `
      <ol class="steps">
        <li><div>Add the HassFleet app repository to that Home Assistant.
          <div style="margin-top:8px;display:flex;flex-wrap:wrap;gap:8px"><a class="btn outlined" href="${ADD_REPO_LINK}" target="_blank" rel="noopener">${ic("open", "xs")}Add to my Home Assistant</a></div>
          <div class="muted" style="margin-top:6px;font-size:14px">Or by hand: Settings › Apps › Install app › ⋮ › Repositories, add <span class="mono">${esc(REPO_URL)}</span></div></div></li>
        <li><div>Install <b>HassFleet Connector</b> from the app store.</div></li>
        <li><div>Open the app's <b>Configuration</b> tab, paste this connection key, save, and start the app.${keyBox}
          <div class="muted" style="margin-top:6px;font-size:14px">The key works once and expires in 7 days.</div></div></li>
      </ol>`;
    } else {
      const compose = `services:
  hassfleet-connector:
    image: ghcr.io/thetractorhacker/hassfleet-connector:latest
    restart: unless-stopped
    environment:
      HASSFLEET_KEY: "${W.key}"
      HA_URL: "http://192.168.1.10:8123"
      HA_TOKEN: "paste-your-long-lived-token"
    volumes:
      - ./hassfleet-connector:/data
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    read_only: true
    mem_limit: 512m
    pids_limit: 100`;
      steps = `
      <ol class="steps">
        <li><div>In that Home Assistant, open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token (the user must be an administrator).</div></li>
        <li><div>Add this service to a Compose file on the same machine, fill in <b>HA_URL</b> and <b>HA_TOKEN</b>, and run <span class="mono">docker compose up -d</span>.
          <div class="copybox"><span class="mono" id="wcompose">${esc(compose)}</span><button class="icon-btn sm" data-w="copy-compose" aria-label="Copy Compose file">${ic("copy", "s")}</button></div></div></li>
      </ol>`;
    }
    const done = W.inst && W.inst.online && W.inst.status;
    set(`${opts.reconnect ? `<p class="muted" style="margin-top:0">A new key for <b>${esc(W.name)}</b>. The current connection keeps working until the connector uses this key.</p>` : ""}
      ${addressRow()}${steps}<div id="wwait">${waitingRow()}</div>`,
      `<button class="btn plain" data-w="cancel">${opts.inSetup ? "Back" : "Cancel"}</button>
       <button class="btn filled" data-w="finish" ${done ? "" : "disabled"}>Continue</button>`);
  }

  function directStep() {
    set(`
      ${W.error ? `<p class="form-error">${esc(W.error)}</p>` : ""}
      <ol class="steps">
        <li><div>In that Home Assistant, open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token. Use an administrator account, otherwise Repairs stay empty.</div></li>
        <li><div>Enter the address ${brandHtml()} can reach and paste the token.</div></li>
      </ol>
      <div class="field"><label for="wu">Home Assistant URL</label><input id="wu" autocomplete="off" data-bwignore placeholder="http://192.168.1.10:8123 or https://….ui.nabu.casa" value="${esc(W.url || "")}"></div>
      <div class="field"><label for="wt">Long-lived access token</label><textarea id="wt" autocomplete="off" data-bwignore spellcheck="false"></textarea><span class="hint">Stored encrypted. You can revoke it in Home Assistant at any time.</span></div>
      <div id="wwait"></div>`,
      `<button class="btn plain" data-w="back">Back</button><button class="btn filled" data-w="connect">Connect</button>`);
    $("#wu", opts.mount).focus();
  }

  function doneStep() {
    stopWizardTimer();
    const st = W.inst.status || {};
    const ups = (st.updates || []).length, reps = (st.issues || []).length;
    set(`
      <div class="waiting ok">${ic("ok")}<div><b>${esc(W.name)} is connected.</b></div></div>
      <div class="summary">
        <div><span>Version</span>${esc(st.version || "–")}</div>
        <div><span>Installation</span>${esc(st.install_type || "–")}</div>
        <div><span>Updates</span>${ups ? `${ups} available` : "Up to date"}</div>
        <div><span>Repairs</span>${reps || "None"}</div>
      </div>`,
      `<span></span><button class="btn filled" data-w="close">${opts.inSetup ? "Next" : "Finish"}</button>`);
  }

  function poll() {
    stopWizardTimer();
    const tick = async () => {
      try {
        const inst = await api("GET", `/api/instances/${W.id}`, undefined, true);
        // For a new key on an existing instance, wait for a fresh connection.
        if (opts.reconnect && inst.since && new Date(inst.since).getTime() < W.startedAt) inst.online = false;
        W.inst = inst;
        const box = $("#wwait", opts.mount);
        if (box) box.innerHTML = waitingRow();
        const fin = $("[data-w=finish]", opts.actions);
        if (fin) fin.disabled = !(inst.online && inst.status);
        if (W.mode === "direct" && (inst.status || inst.last_error)) {
          if (inst.status) doneStep();
          else if (box) box.innerHTML = `<p class="form-error">${esc(inst.last_error)}</p>`;
        }
      } catch (_) { /* keep waiting */ }
    };
    tick();
    wizardTimer = setInterval(tick, 2000);
  }

  async function onAction(a) {
    if (a === "cancel") return W.step === "connect" && opts.inSetup && !opts.reconnect ? (await cancelToType()) : cancel();
    if (a === "skip") { stopWizardTimer(); return opts.onSkip && opts.onSkip(); }
    if (a === "copy") return copyText(W.key, $("#wkey", opts.mount));
    if (a === "copy-compose") return copyText($("#wcompose", opts.mount).textContent, $("#wcompose", opts.mount));
    if (a === "addr-edit") { W.editAddr = true; W.addrError = ""; connectStep(); const i = $("#wa", opts.mount); i.focus(); i.select(); return; }
    if (a === "addr-cancel") { W.editAddr = false; W.addrError = ""; W.addrValue = null; W.askConfirm = false; return connectStep(); }
    if (a === "addr-save") {
      const value = $("#wa", opts.mount).value;
      try {
        if (W.askConfirm) await api("POST", "/api/security/confirm", { password: $("#wap", opts.mount)?.value || "", code: $("#wac", opts.mount)?.value.trim() || "" });
        await api("POST", "/api/setup/address", { public_address: value });
        await loadMe();
        const r = await api("POST", `/api/instances/${W.id}/key`);
        W.key = r.connection_key; W.editAddr = false; W.addrError = ""; W.addrValue = null; W.askConfirm = false;
        connectStep();
        toast("Address saved. Use the new key below.");
      } catch (err) {
        W.addrValue = value;
        if (err.confirm) {
          // Who has no password confirms at the sign-in provider.
          S.security = await api("GET", "/api/security").catch(() => S.security);
          W.askConfirm = true;
          W.addrError = "Changing the connector address needs your password and a code.";
        } else W.addrError = err.message;
        connectStep();
      }
      return;
    }
    if (a === "back") { W.step = "type"; W.error = ""; return typeStep(); }
    if (a === "close") { stopWizardTimer(); return opts.onDone && opts.onDone(W.id); }
    if (a === "finish") return doneStep();
    if (a === "next") {
      W.name = $("#wn", opts.mount).value.trim();
      if ($("#wg", opts.mount)) W.group = $("#wg", opts.mount).value;
      W.mode = (opts.mount.querySelector("input[name=mode]:checked") || {}).value || "app";
      if (!W.name) { W.error = "Give the home a name."; return typeStep(); }
      W.error = "";
      if (W.mode === "direct") { W.step = "direct"; return directStep(); }
      try {
        const r = await api("POST", "/api/instances", { name: W.name, mode: W.mode, group: W.group });
        W.id = r.id; W.key = r.connection_key; W.step = "connect"; W.inst = null;
        connectStep(); poll();
      } catch (err) { W.error = err.message; typeStep(); }
      return;
    }
    if (a === "connect") {
      W.url = $("#wu", opts.mount).value.trim();
      const token = $("#wt", opts.mount).value.trim();
      const btn = $("[data-w=connect]", opts.actions);
      btn.disabled = true; btn.textContent = "Connecting…";
      try {
        const r = await api("POST", "/api/instances", { name: W.name, mode: "direct", url: W.url, token, group: W.group });
        W.id = r.id; W.error = "";
        $("#wwait", opts.mount).innerHTML = `<div class="waiting"><div class="spinner"></div><div>Connected. Reading the first status…</div></div>`;
        poll();
      } catch (err) { W.error = err.message; directStep(); }
    }
  }

  async function cancelToType() {
    stopWizardTimer();
    if (W.id) {
      const inst = await api("GET", `/api/instances/${W.id}`).catch(() => null);
      if (inst && !inst.enrolled) await api("DELETE", `/api/instances/${W.id}`).catch(() => {});
    }
    W.id = null; W.step = "type"; typeStep();
  }

  const handler = (e) => {
    const b = e.target.closest("[data-w]");
    if (b && (opts.mount.contains(b) || opts.actions.contains(b))) { e.preventDefault(); onAction(b.dataset.w); }
  };
  opts.mount.onclick = handler;
  opts.actions.onclick = handler;
  opts.mount.onkeydown = (e) => {
    if (e.key !== "Enter" || e.target.tagName !== "INPUT") return;
    e.preventDefault();
    const b = e.target.id === "wa" ? $("[data-w=addr-save]", opts.mount) : opts.actions.querySelector(".btn.filled:not(:disabled)");
    if (b) b.click();
  };

  if (opts.reconnect) {
    const inst = opts.reconnect;
    W.name = inst.name; W.mode = inst.mode; W.id = inst.id;
    api("POST", `/api/instances/${inst.id}/key`).then((r) => {
      W.key = r.connection_key; W.step = "connect"; connectStep(); poll();
    }).catch((err) => set(`<p class="form-error">${esc(err.message)}</p>`, `<button class="btn plain" data-w="cancel">Close</button>`));
  } else {
    typeStep();
  }
  return { cancel };
}

// ---- dialogs and menus --------------------------------------------------------

// focusKey remembers an element so that the keyboard can return to it, also
// after the page around it was written anew.
function focusKey(el) {
  if (!el || el === document.body) return null;
  let sel = "";
  if (el.id) sel = `#${CSS.escape(el.id)}`;
  else if (el.tagName === "SUMMARY" && el.parentElement.dataset.key) sel = `details[data-key="${CSS.escape(el.parentElement.dataset.key)}"] > summary`;
  else {
    const data = [...el.attributes].filter((a) => a.name.startsWith("data-")).map((a) => `[${a.name}="${CSS.escape(a.value)}"]`).join("");
    if (data) sel = el.tagName + data;
    else if (el.getAttribute("href")) sel = `a[href="${CSS.escape(el.getAttribute("href"))}"]`;
  }
  // A home can be linked to from more than one place on a page.
  const n = sel ? [...document.querySelectorAll(sel)].indexOf(el) : 0;
  return { el, sel, n };
}
function findKey(key) {
  const all = document.querySelectorAll(key.sel);
  return all[key.n] || all[0];
}
function focusBack(key) {
  if (!key) return;
  const el = key.el.isConnected ? key.el : key.sel && findKey(key);
  if (el) el.focus({ preventScroll: true });
}

// openDialog shows a dialog, one at a time. While it is open the page behind
// cannot be used or scrolled. onClose runs however it closes: a button, Escape,
// another dialog or another page.
function openDialog(title, bodyHtml, actionsHtml, onClose) {
  const old = $("#dialog");
  // One that takes another's place gives the keyboard back to where that came from.
  const back = old ? old.back : focusKey(document.activeElement);
  closeDialog(false);
  const scrim = document.createElement("div");
  scrim.className = "scrim";
  scrim.id = "dialog";
  scrim.back = back;
  scrim.onClose = onClose;
  scrim.innerHTML = `<div class="dialog" role="dialog" aria-modal="true" aria-labelledby="dlg-t">
    <div class="dh"><h2 id="dlg-t">${title}</h2><button class="icon-btn" type="button" data-close aria-label="Close">${ic("close")}</button></div>
    <div class="db" id="dlg-b">${bodyHtml}</div>
    <div class="da" id="dlg-a">${actionsHtml || ""}</div></div>`;
  document.body.appendChild(scrim);
  placeToast();
  app().inert = true;
  const bar = window.innerWidth - document.documentElement.clientWidth;
  document.documentElement.classList.add("dlg-open");
  document.body.style.paddingRight = bar > 0 ? `${bar}px` : "";
  // The cross and Escape close every dialog; some do more besides, and read
  // the dialog first.
  scrim.addEventListener("click", (e) => { if (e.target.closest("[data-close]")) setTimeout(() => { if (scrim.isConnected) closeDialog(); }, 0); });
  Dropdown.enhance(scrim);
  const first = scrim.querySelector(".db input[type=radio]:checked")
    || scrim.querySelector(".db input:not([type=hidden]):not([disabled]):not([hidden]), .db textarea, .db .dd-btn, .db button:not([disabled]):not([hidden]), .da .btn:not([disabled])")
    || scrim.querySelector("[data-close]");
  first.focus({ preventScroll: true });
  return { body: $("#dlg-b"), actions: $("#dlg-a"), close: closeDialog, el: scrim };
}
// closeDialog also gives the keyboard back, unless restore is false.
function closeDialog(restore = true) {
  stopWizardTimer();
  const d = $("#dialog");
  if (!d) return;
  d.remove();
  placeToast();
  app().inert = false;
  document.documentElement.classList.remove("dlg-open");
  document.body.style.paddingRight = "";
  if (restore) focusBack(d.back);
  if (d.onClose) d.onClose();
}
// trapTab keeps Tab inside the open dialog.
function trapTab(e, dialog) {
  const all = [...dialog.querySelectorAll("a[href], button, input, textarea, summary")].filter((x) => !x.disabled && x.getClientRects().length);
  if (!all.length) return;
  const at = all.indexOf(document.activeElement);
  if (e.shiftKey ? at > 0 : at >= 0 && at < all.length - 1) return;
  e.preventDefault();
  all[e.shiftKey ? all.length - 1 : 0].focus();
}

function openAddWizard(reconnect, group) {
  let wizard = null, done = false;
  // Left by the cross, Escape or another page: a key never used is cleaned up.
  const d = openDialog(reconnect ? `New connection key` : "Add a home", "", "", () => { if (!done && wizard) wizard.cancel(); });
  wizard = startWizard({
    mount: d.body, actions: d.actions, reconnect, group,
    onCancel: () => { done = true; if (d.el.isConnected) closeDialog(); refreshAll(); },
    onDone: async (id) => { done = true; closeDialog(); await refreshAll(); if (!reconnect) location.hash = `#/instance/${encodeURIComponent(id)}`; },
  });
}

function confirmDialog(title, text, okLabel, danger) {
  return new Promise((resolve) => {
    const d = openDialog(esc(title), `<p>${text}</p>`,
      `<button class="btn plain" data-r="0">Cancel</button><button class="btn ${danger ? "danger" : "filled"}" data-r="1">${esc(okLabel)}</button>`, () => resolve(false));
    d.el.addEventListener("click", (e) => {
      const b = e.target.closest("[data-r]");
      if (!b) return;
      resolve(b.dataset.r === "1");
      closeDialog();
    });
  });
}

function promptDialog(title, label, value) {
  return new Promise((resolve) => {
    const d = openDialog(esc(title), `<form id="pd-form" novalidate><div class="field"><label for="pd">${esc(label)}</label><input id="pd" autocomplete="off" data-bwignore maxlength="60" value="${esc(value)}"></div></form>`,
      `<button class="btn plain" type="button" data-x="cancel">Cancel</button><button class="btn filled" type="submit" form="pd-form">Save</button>`, () => resolve(null));
    $("#pd").focus();
    d.actions.querySelector("[data-x=cancel]").onclick = closeDialog;
    $("#pd-form").onsubmit = (e) => { e.preventDefault(); resolve($("#pd").value); closeDialog(); };
  });
}

// ---- the overflow menus ----

let menu = null; // the open one: what opened it, and where that was
function closeMenu(back) {
  const m = menu;
  menu = null;
  // Also the click that was waiting to close it, or it closes the next menu.
  document.removeEventListener("click", outsideMenu);
  document.querySelectorAll(".popmenu").forEach((x) => x.remove());
  if (!m) return;
  m.anchor.setAttribute("aria-expanded", "false");
  if (back === true) focusBack(m.key);
}
function outsideMenu(e) { if (!e.target.closest(".popmenu")) closeMenu(); }
function openMenu(anchor, items, head = "") {
  closeMenu();
  const m = document.createElement("div");
  m.className = "popmenu";
  m.setAttribute("role", "menu");
  m.innerHTML = (head ? `<div class="head">${head}</div>` : "") + items.map((it, i) => `<button type="button" role="menuitem" data-i="${i}" class="${it.danger ? "danger" : ""}">${ic(it.icon)}${it.hint ? `<span>${esc(it.label)}<small>${esc(it.hint)}</small></span>` : esc(it.label)}</button>`).join("");
  document.body.appendChild(m);
  // Below its button, or above it when there is no room below.
  const r = anchor.getBoundingClientRect(), h = m.offsetHeight;
  const below = window.innerHeight - r.bottom - 12, above = r.top - 12;
  const up = h > below && above > below, room = up ? above : below;
  if (h > room) m.style.maxHeight = `${room}px`;
  m.style.top = `${up ? r.top - 4 - Math.min(h, room) : r.bottom + 4}px`;
  m.style.left = `${Math.max(8, Math.min(r.right, window.innerWidth - 8) - m.offsetWidth)}px`;
  menu = { anchor, key: focusKey(anchor), top: r.top };
  anchor.setAttribute("aria-expanded", "true");
  m.addEventListener("click", (e) => {
    const b = e.target.closest("[data-i]");
    if (b) { closeMenu(true); items[+b.dataset.i].run(); }
  });
  m.addEventListener("keydown", (e) => {
    const all = [...m.querySelectorAll("[role=menuitem]")], at = all.indexOf(document.activeElement);
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: all.length - 1 }[e.key];
    if (to !== undefined) { e.preventDefault(); all[(to + all.length) % all.length].focus(); }
    else if (e.key === "Tab") closeMenu(true); // Tab goes on from the button
    else if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); closeMenu(true); }
  });
  m.querySelector("[role=menuitem]")?.focus({ preventScroll: true });
  setTimeout(() => { if (menu) document.addEventListener("click", outsideMenu); }, 0);
}
// A menu does not stay behind when what opened it moves away.
window.addEventListener("scroll", () => { if (menu && Math.abs(menu.anchor.getBoundingClientRect().top - menu.top) > 2) closeMenu(); }, true);
window.addEventListener("resize", () => closeMenu());

// ---- shell ------------------------------------------------------------------------

// updatesOf is what the Updates page lists of a home. The counts use it too.
const updatesOf = (i) => (i.status && !i.status.not_running ? i.status.updates : []);

function counts() {
  let updates = 0, repairs = 0, backups = 0, offline = 0;
  for (const i of S.instances) {
    updates += updatesOf(i).length;
    if (i.status) repairs += problems(i);
    if (i.backup_overdue) backups++;
    if (!i.online && !waiting(i)) offline++;
  }
  return { updates, repairs, backups, offline };
}

const initials = (name) => (String(name || "").split(/[\s._@-]+/).filter(Boolean).slice(0, 2).map((w) => w.charAt(0)).join("") || "?").toUpperCase();
const roleLabel = () => isAdmin() ? "Admin" : isCustomer() ? customerName() || "Customer" : "IT staff";
const customerName = () => (S.me && S.me.user && S.me.user.customer && S.me.user.customer.name) || "";

function navHtml() {
  let r = route();
  if (r === "instance") r = !isCustomer() && S.groups.length ? "customers" : "fleet";
  if (r === "customer") r = "customers";
  const c = counts();
  // word is left out on a phone, where only the number fits.
  const nav = (id, icon, label, count, word = "", cls = "") => `<a href="#/${id}" class="${r === id ? "sel " : ""}${cls}" ${r === id ? `aria-current="page"` : ""}>${ic(icon)}<span>${label}</span>${count ? `<span class="badge">${count}${word ? `<span class="bw"> ${word}</span>` : ""}</span>` : ""}</a>`;
  if (isCustomer()) return nav("fleet", "fleet", "My homes", c.offline, "offline") + nav("updates", "update", "Updates", c.updates) + nav("activity", "history", "History");
  return nav("fleet", "fleet", "Overview", c.offline, "offline") + nav("customers", "folder", "Customers") +
    nav("updates", "update", "Updates", c.updates) + nav("repairs", "wrench", "Repairs", c.repairs) +
    nav("activity", "history", "Activity", 0, "", "desk-only") + nav("settings", "cog", "Settings", 0, "", "desk-only") +
    `<button type="button" class="phone-only ${r === "activity" || r === "settings" ? "sel" : ""}" data-a="more-nav" aria-haspopup="menu">${ic("dots")}<span>More</span></button>`;
}

function renderShell() {
  const name = S.me.user.username;
  // On the same page the keyboard stays where it was.
  const a = document.activeElement, keep = a && app().contains(a) && (S.shownHash === location.hash || a.closest(".appbar")) ? focusKey(a) : null;
  app().innerHTML = `
  <header class="appbar"><div class="appbar-in">
    <a class="brand" href="#/fleet">${brandMark()}</a>
    <nav class="navpills" id="nav-main" aria-label="Main">${navHtml()}</nav>
    <div class="gsearch" role="search">${ic("magnify", "s")}<input id="gsearch" data-bwignore type="search" autocomplete="off" placeholder="Search" aria-label="${isCustomer() ? "Find a home" : "Find a customer or home"}"><div class="gresults" id="gresults" hidden></div></div>
    <button class="icon-btn phone-only" data-a="search" aria-label="Search" style="margin-left:auto">${ic("magnify")}</button>
    <button class="userbtn desk-only" data-a="account" aria-haspopup="menu"><span class="initials">${esc(initials(name))}</span><span><span class="un">${esc(name)}</span><span class="ur">${esc(roleLabel())}</span></span></button>
    <button class="icon-btn phone-only" data-a="account" aria-label="Menu: settings and account" aria-haspopup="menu">${ic("menu")}</button>
  </div><div class="downbar" id="down" role="status" hidden></div></header>
  <main id="page"></main>`;
  renderPage();
  showDown();
  placeToast();
  focusBack(keep);
}

function accountMenu(anchor) {
  const t = getTheme();
  const go = (h) => () => { location.hash = h; };
  const items = [
    { icon: "shield", label: "Security", run: go("#/settings/security") },
    { icon: THEME_ICON[t], label: `Theme: ${THEME_LABEL[t]}`, run: () => {
      const order = ["auto", "light", "dark"];
      const next = order[(order.indexOf(getTheme()) + 1) % order.length];
      setTheme(next); toast(`Theme: ${THEME_LABEL[next]}`);
      if (route() === "settings") renderPage();
    } },
  ];
  if (!isCustomer()) {
    items.push({ icon: "cog", label: "Settings", run: go("#/settings") });
    items.push({ icon: "star", label: "What's new", run: () => showWhatsNew(true) });
    items.push({ icon: "info", label: "About", run: go("#/settings/about") });
  }
  items.push({ icon: "logout", label: "Log out", run: logOut });
  openMenu(anchor, items, `<b>${esc(S.me.user.username)}</b>${esc(roleLabel())}`);
}

async function logOut() {
  await api("POST", "/api/logout").catch(() => {});
  forgetSignIn();
}

// forgetSignIn drops what this page read and shows the sign-in screen.
function forgetSignIn() {
  S.me.logged_in = false;
  S.security = S.settings = S.users = S.notify = S.sso = null;
  S.events = [];
  S.cust = "";
  S.down = false;
  sayBox.textContent = "";
  render();
}

// searchResults fills the box under the search field in the header.
function searchResults() {
  const input = $("#gsearch"), box = $("#gresults");
  if (!input || !box) return;
  const q = input.value.trim().toLowerCase();
  box.hidden = !q;
  if (!q) return;
  const customers = isCustomer() ? [] : S.groups.filter((g) => g.name.toLowerCase().includes(q)).slice(0, 5);
  const homes = byState(S.instances.filter((i) => matches(i, q))).slice(0, 8);
  box.innerHTML = customers.map((g) => `<a href="#/customers/${encodeURIComponent(g.id)}">${ic("folder")}<span><b>${esc(g.name)}</b><small>Customer · ${plural(homesOf(g.id).length, "home")}</small></span></a>`).join("") +
    homes.map(({ i, s }) => `<a href="#/instance/${encodeURIComponent(i.id)}">${house(s, 32)}<span><b>${esc(i.name)}</b><small>${esc([groupName(i.group), s.short].filter(Boolean).join(" · "))}</small></span></a>`).join("") ||
    `<div class="none">Nothing matches "${esc(input.value.trim())}".</div>`;
}

function renderPage() {
  const page = $("#page");
  if (!page) return;
  // Keep the keyboard where it was: the page is written anew.
  const a = document.activeElement, keep = a && page.contains(a) && S.shownHash === location.hash ? { ...focusKey(a), from: a.selectionStart, to: a.selectionEnd } : null;
  const r = route();
  if (r === "fleet") page.innerHTML = isCustomer() ? myHomesPage(S.instances, S.me.user.username, S.me.user.level || "view") : overviewPage();
  else if (r === "customers") page.innerHTML = customersPage();
  else if (r === "customer") page.innerHTML = customerPage();
  else if (r === "updates") page.innerHTML = updatesPage();
  else if (r === "repairs") page.innerHTML = repairsPage();
  else if (r === "activity") page.innerHTML = activityPage();
  else if (r === "settings") page.innerHTML = settingsPage();
  else if (r === "instance") { page.innerHTML = instancePage(); drawTrends(); }
  const notes = insecureNote() + (r === "fleet" || r === "settings" ? proxyNote() : "");
  if (notes) {
    const narrow = page.firstElementChild && page.firstElementChild.classList.contains("narrow");
    page.insertAdjacentHTML("afterbegin", `<div class="page${narrow ? " narrow" : ""}" style="padding-bottom:0">${notes}</div>`);
  }
  S.shownHash = location.hash;
  Dropdown.enhance(page);
  settle(page);
  if (keep && keep.sel) {
    const el = findKey(keep);
    if (el) {
      el.focus({ preventScroll: true });
      try { if (keep.from != null) el.setSelectionRange(keep.from, keep.to); } catch (_) { /* not a text field */ }
    }
  }
}

// ---- work under way ------------------------------------------------------------------

// installing: HassFleet installs updates there, or Home Assistant says one is
// being installed, such as one started there. Not one that has said so for so
// long that HassFleet stopped following it (stalled).
const installing = (i) => !!(i.updating || !i.stalled && i.online && !i.not_running && i.status && i.status.updates.some((u) => u.in_progress));

// Each kind of work moves in its own way (see "work under way" in app.css).
const busyIcon = (kind, still) => `<svg class="bi ${kind}${still ? " still" : ""}" viewBox="0 0 24 24" aria-hidden="true" focusable="false">${GLYPH[kind]}</svg>`;
const SPIN = `<span class="spinner" aria-hidden="true"></span>`;

const barKey = (i, u) => `${i.id}|${u.entity_id}|${u.latest}`;

// bar is a progress bar. Without a number it only says that work goes on: no
// percentage is made up. stale is a home that does not answer just now.
function bar(key, label, percent, stale) {
  const known = typeof percent === "number";
  return `<span class="pbar${known ? "" : " unknown"}${stale ? " stale" : ""}" role="progressbar" aria-label="${esc(label)}" aria-valuemin="0" aria-valuemax="100"${known ? ` aria-valuenow="${percent}"` : ""}><span${known ? ` data-bar="${esc(key)}" data-to="${percent}" style="width:${percent}%"` : ""}></span></span>`;
}

// workBar is the bar under a home for what goes on there now.
function workBar(i) {
  // Not answering is what a restart does, so its bar goes on moving.
  const stale = !i.restarting && (!i.online || !!i.last_error);
  let label = "", text = "", key = "", percent;
  if (i.restarting) {
    if (i.restarting.queued) return "";
    label = `Restarting ${i.name}`;
  } else if (i.copying) label = `Copying a backup of ${i.name}`;
  else if (i.backing_up) {
    if (i.backing_up.queued || !i.online) return "";
    label = `Backing up ${i.name}`;
  } else if (installing(i)) {
    const u = i.status && i.status.updates.find((x) => x.in_progress);
    const run = i.run || [];
    label = u ? `Installing ${u.title} on ${i.name}` : `Installing updates on ${i.name}`;
    if (u) [key, percent] = [barKey(i, u), u.percent];
    text = [u ? `${u.title}${typeof percent === "number" ? ` · ${percent}%` : ""}` : "",
      run.length > 1 ? `${run.filter((r) => r.done).length} of ${run.length} installed` : "",
      run.some((r) => r.failed) ? `${run.filter((r) => r.failed).length} did not install` : "",
      stale ? "not answering right now" : ""].filter(Boolean).join(" · ");
  } else return "";
  return `<span class="work">${bar(key, label, percent, stale)}${text ? `<span class="work-t">${esc(text)}</span>` : ""}</span>`;
}

// sinceOf is when the animation of key started, on the page's clock: now when
// it is new, else long ago, so that it shows how it ended without moving.
function sinceOf(key, isNew) {
  if (!(key in S.since)) S.since[key] = isNew ? Math.max(1, document.timeline.currentTime) : 0;
  return S.since[key];
}
const outcomeSince = (i) => sinceOf(`${i.id}|${i.outcome.at}`, S.fresh.has(`${i.id}|${i.outcome.at}`));

// mark is a check mark that draws itself, or a still sign that it failed.
const mark = (ok, since, size = "") => ok
  ? `<span class="mark ok ${size}" data-since="${since}"><svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><circle cx="12" cy="12" r="10" pathLength="1"/><path d="M7.5 12.5l3 3 6-6.5" pathLength="1"/></svg></span>`
  : `<span class="mark bad ${size}">${ic("alert")}</span>`;

const OUTCOME = {
  update: ["Updates installed", "Update did not finish"], restart: ["Restart finished", "Restart did not finish"],
  backup: ["Backup made", "Backup not made"], copy: ["Backup copied", "Backup copy failed"],
};
const outcomeHead = (o) => (OUTCOME[o.kind] || OUTCOME.update)[o.ok ? 0 : 1];

// outcomeBanner says on a home how the last action ended, for a few minutes.
function outcomeBanner(i) {
  const o = i.outcome;
  if (!o) return "";
  const more = o.text && o.text !== `${outcomeHead(o)}.`;
  return `<div class="outcome ${o.ok ? "ok" : "bad"}">${mark(o.ok, outcomeSince(i))}<div><div class="t1">${outcomeHead(o)}</div>${o.errors ? failedList(i, o) : more ? `<div>${esc(o.text)}</div>` : ""}</div></div>`;
}
// What is said of an update without a reason, and where to look.
const lookThere = (o) => `${o.no_reason || "No reason was given."} Look under Settings › System › Logs in its Home Assistant.`;
// failedList names each update that did not install, with what Home Assistant
// said about it. All of it is text from the home.
function failedList(i, o) {
  const silent = o.errors.filter((e) => !e.reason);
  // Beside reasons, the note has to say which updates it is about.
  const who = silent.length < o.errors.length ? `For ${silent.map((e) => e.title).join(", ")}: ` : "";
  return `<ul class="failed">${o.errors.map((e) => `<li><b>${esc(e.title)}</b>${e.installed ? ` (still ${esc(e.installed)})` : ""}${e.reason ? `<span class="why-said">Reason: ${esc(e.reason)}</span>` : ""}</li>`).join("")}</ul>${
    silent.length ? `<div class="small">${esc(who + lookThere(o))}</div>` : ""}${
    o.note ? `<div class="small">${esc(o.note)}</div>` : ""}${
    (o.updated || []).length ? `<div>Updated: ${esc(o.updated.join(", "))}.</div>` : ""}${
    o.errors.some((e) => e.needs_acceptance) && canAcceptNow(i) ? `<div>${warningButton(i, "outlined")}</div>` : ""}`;
}
// outcomeLine is the same on one line, under a home in a list, with the first
// reason.
function outcomeLine(i) {
  const o = i.outcome;
  if (!o) return "";
  let why = "";
  if (o.errors && o.errors.length) {
    const e = o.errors.find((x) => x.reason), rest = o.errors.length - 1;
    why = `${(e || o.errors[0]).title}: ${e ? e.reason : lookThere(o)}${rest ? ` (and ${rest} more)` : ""}`;
  }
  return `<span class="said">${mark(o.ok, outcomeSince(i))}<span>${outcomeHead(o)}${why ? `<span class="why-said clamp" title="${esc(why)}">${esc(why)}</span>` : ""}</span></span>`;
}

// followWork takes in what was just read: a bar never moves back, and what
// starts, gets on and ends is read aloud, a few words at a time.
function followWork(was) {
  const said = [];
  for (const i of S.instances) {
    for (const u of i.status ? i.status.updates : []) {
      const key = barKey(i, u);
      if (!u.in_progress) {
        if (!i.updating) { delete S.reached[key]; delete S.barsAt[key]; delete S.quarter[key]; }
        continue;
      }
      if (typeof u.percent !== "number") continue;
      u.percent = S.reached[key] = Math.max(u.percent, S.reached[key] || 0);
      // Quarters only, and only of the home that is looked at.
      const q = Math.floor(u.percent / 25);
      if (route() === "instance" && S.detailId === i.id && q > 0 && q < 4 && q > (S.quarter[key] || 0)) {
        S.quarter[key] = q;
        said.push(`${u.title}: ${u.percent} percent.`);
      }
    }
    const old = was.get(i.id);
    if (!old) continue;
    // What was started here has its own message already.
    if (i.updating && !old.updating && !S.startedHere.delete(i.id)) said.push(`Installing updates on ${i.name}.`);
    const o = i.outcome;
    if (o && (!old.outcome || old.outcome.at !== o.at)) {
      S.fresh.add(`${i.id}|${o.at}`);
      said.push(`${i.name}: ${outcomeHead(o)}. ${o.text || ""}`);
    }
  }
  if (said.length) say(said.join(" "));
}

// say reads a message to screen readers from a place that is never redrawn.
const sayBox = Object.assign(document.createElement("div"), { className: "sr" });
sayBox.setAttribute("role", "status");
document.body.appendChild(sayBox);
function say(text) {
  sayBox.textContent = "";
  setTimeout(() => { sayBox.textContent = text; }, 100);
}

// settle keeps what moves where it was when the page is written anew: bars go
// on from the width they had, and animations follow the page's own clock
// instead of starting over.
function settle(root) {
  const bars = [...root.querySelectorAll("[data-bar]")];
  for (const el of bars) {
    const from = S.barsAt[el.dataset.bar], to = +el.dataset.to;
    if (from === undefined || from >= to) continue;
    el.style.width = `${from}%`;
    void el.offsetWidth; // the width to move from
    el.style.width = `${to}%`;
  }
  for (const el of bars) S.barsAt[el.dataset.bar] = +el.dataset.to;
  if (!root.getAnimations) return;
  for (const a of root.getAnimations({ subtree: true })) {
    if (!a.animationName) continue;
    const el = a.effect && a.effect.target, once = el && el.closest("[data-since]");
    if (once) a.startTime = +once.dataset.since;
    else if (a.effect.getTiming().iterations === Infinity) a.startTime = 0;
  }
}

// ---- homes: one house, a few words ---------------------------------------------------

const HOUSE = "M21.6 4.9a4 4 0 0 1 4.8 0l16 12.2a4 4 0 0 1 1.6 3.2V41a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V20.3a4 4 0 0 1 1.6-3.2z";
const GLYPH = {
  offline: `<path d="M3 3l18 18"/><path d="M8.5 8.6A6 6 0 0 0 6.6 10 4.3 4.3 0 0 0 7.5 18.5H17"/><path d="M11 6.2a6 6 0 0 1 6.9 5 3.6 3.6 0 0 1 2.6 5"/>`,
  plug: `<path d="M9 3v5"/><path d="M15 3v5"/><path d="M6 8h12v3a6 6 0 0 1-12 0z"/><path d="M12 17v4"/>`,
  up: `<g class="m"><path d="M12 19V6"/><path d="M6.5 11.5L12 6l5.5 5.5"/></g>`,
  check: `<path d="M5 12.5l4.5 4.5L19 7.5"/>`,
  disk: `<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M4 14h16"/><path d="M8 17.2h.01"/>`,
  backup: `<path d="M4 12a8 8 0 1 0 2.6-5.9"/><path d="M4 4v4.5h4.5"/><path d="M12 8v4.5l3 1.8"/>`,
  battery: `<rect x="3" y="7" width="15" height="10" rx="2"/><path d="M21 10.5v3"/><path d="M6.5 10.5v3"/>`,
  restart: `<g class="m"><path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 4v5h-5"/></g>`,
  store: `<path d="M4 14v3a3 3 0 0 0 3 3h10a3 3 0 0 0 3-3v-3"/><g class="m"><path d="M12 3v11"/><path d="M7.5 9.5L12 14l4.5-4.5"/></g>`,
  copy: `<rect x="3.5" y="3.5" width="12" height="12" rx="2.5"/><g class="m"><rect x="8.5" y="8.5" width="12" height="12" rx="2.5"/></g>`,
  wait: `<circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/>`,
  alert: `<path d="M12 5v8.5"/><path d="M12 18h.01"/>`,
  device: `<path d="M5 11a10 10 0 0 1 14 0"/><path d="M8.5 14.5a5 5 0 0 1 7 0"/><path d="M12 18.5h.01"/>`,
};
const house = (s, size) => `<svg class="house ${s.level} g-${s.icon}" width="${size}" height="${size}" viewBox="0 0 48 48" aria-hidden="true" focusable="false"><path class="body" d="${HOUSE}"/><g class="glyph" transform="translate(13 17) scale(0.92)">${GLYPH[s.icon]}</g></svg>`;

const plural = (n, one, many) => `${n} ${n === 1 ? one : many || one + "s"}`;
const WORDS = ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"];
const word = (n) => WORDS[n] || String(n);
const andList = (a) => a.length > 1 ? a.slice(0, -1).join(", ") + " and " + a[a.length - 1] : a[0] || "";
const whenText = (iso) => ago(iso).replace(/^(Today|Yesterday|Just)/, (m) => m.toLowerCase());
function spanText(iso) {
  const m = Math.max(1, Math.round((Date.now() - new Date(iso)) / 60000));
  if (m < 60) return plural(m, "minute");
  if (m < 2880) return plural(Math.floor(m / 60), "hour");
  return plural(Math.floor(m / 1440), "day");
}
const batteryText = (b) => b.level >= 0 ? `${b.name} at ${b.level}%` : b.name;

// waiting tells whether a home's connector has never connected.
const waiting = (i) => i.mode !== "direct" && i.enrolled === false;

// homeState is the one thing to say about a home: how bad, which glyph, a
// word for a list, a sentence, and what to do about it. The order is the
// order in which homes are listed.
function homeState(i) {
  const is = (rank, level, icon, short, head, text, action) => ({ rank, level, icon, short, head, text, action });
  const st = i.status;
  const see = (to, label) => ({ to, label });
  if (waiting(i)) return is(6, "wait", "wait", "Not connected", "Waiting for the connector",
    isCustomer() ? "Your IT team is still setting it up." : "It has not connected yet. Paste its connection key into the connector.", see("", isCustomer() ? "View details" : "See what to do"));
  if (i.restarting) return is(8, "busy", i.restarting.queued ? "wait" : "restart", "Restarting", i.restarting.queued ? "Waiting to restart" : "Restarting", named("HassFleet waits until it is running again."), see("", "View home"));
  if (i.backing_up && i.online) return is(8, "busy", i.backing_up.queued ? "wait" : i.copying ? "copy" : "store", "Backing up", i.backing_up.queued ? "Waiting to back up" : i.copying ? "Copying the backup" : "Making a backup", "You can leave this page; it goes on by itself.", see("backups", "View backups"));
  if (!i.online) return is(0, "bad", "offline", "Offline", i.last_ok ? `Offline for ${spanText(i.last_ok)}` : "Offline",
    `${i.last_ok ? `Last seen ${whenText(i.last_ok)}. ` : ""}Check that it has power and internet.`, see("", isCustomer() ? "View details" : "See what to check"));
  if (i.last_error) return is(1, "bad", "alert", "Error", "Something is wrong", i.last_error, see("", "View home"));
  if (installing(i)) return is(8, "busy", "up", "Updating", "Installing updates", "It can restart while it does.", see("updates", "View updates"));
  if (i.not_running) return is(8, "busy", "restart", "Starting", "Not running yet", "It answers, but Home Assistant is still starting or stopping.", see("", "View home"));
  const o = i.outcome;
  if (o && !o.ok) return is(2, "warn", "alert", "Failed", outcomeHead(o), o.text, see({ update: "updates", backup: "backups", copy: "backups" }[o.kind] || "", "View details"));
  if (!st) return is(8, "busy", "wait", "Reading", "Reading its status", "The first numbers are here in a moment.", see("", "View home"));
  const disk = diskPct(i);
  const full = () => is(3, "warn", "disk", `Disk ${disk}% full`, `Disk is ${disk}% full`, "Backups and updates can fail when the disk fills up.", see("health", "See disk use"));
  if (disk !== null && disk >= DISK_FULL) return full();
  const failed = st.failed_entries || [];
  if (failed.length) return is(2, "warn", "plug", "Needs a fix", failed.length === 1 ? "One integration did not set up" : `${failed.length} integrations did not set up`,
    failed[0].reason ? `${failed[0].title || failed[0].domain} reported: “${failed[0].reason.replace(/[.!?]+$/, "")}”.` : `${failed[0].title || failed[0].domain} is not working.`, see("repairs", "Look at the repair"));
  if (st.issues.length) return is(2, "warn", "plug", "Needs a fix", st.issues.length === 1 ? "One repair to look at" : `${st.issues.length} repairs to look at`, st.issues[0].title, see("repairs", "Look at the repair"));
  const b = st.backup;
  if (i.backup_overdue) return is(4, "warn", "backup", "No backup", b && b.last_backup ? `No backup for ${spanText(b.last_backup)}` : "No backup yet",
    b && b.last_backup ? `The last good backup was made ${whenText(b.last_backup)}.` : "There is no backup of this home yet.", canBackupNow(i) ? { backup: true, label: "Back up now" } : see("backups", "See backups"));
  const h = st.health;
  if (h && h.low_battery.length) return is(5, "warn", "battery", "Low battery", h.low_battery.length === 1 ? "One battery is low" : `${h.low_battery.length} batteries are low`,
    andList(h.low_battery.slice(0, 3).map(batteryText)) + ".", see("health", "See the sensors"));
  if (h && h.unavailable.length) return is(5, "warn", "device", plural(h.unavailable.length, "device") + " down", `${plural(h.unavailable.length, "device")} not responding`,
    andList(h.unavailable.slice(0, 3).map((d) => d.name)) + ".", see("health", "See the devices"));
  if (disk !== null && disk >= 80) return full();
  const ups = st.not_running ? [] : st.updates;
  if (ups.length) {
    const core = ups.find((u) => u.kind === "core");
    // Ready are those HassFleet can install.
    const here = ups.filter((u) => u.can_install).length, there = ups.length - here;
    return is(7, "info", "up", plural(ups.length, "update"), here ? `${plural(here, "update")} ${here === 1 ? "is" : "are"} ready` : `${plural(ups.length, "update")} to install on the device`,
      `${core ? `Includes Home Assistant Core ${core.latest}.` : `${andList(ups.slice(0, 2).map((u) => u.title))}${ups.length > 2 ? " and more" : ""}.`}${here && there ? ` ${there} more to install on the device.` : ""}`, see("updates", "Review updates"));
  }
  return is(9, "ok", "check", "All good", "Everything is working",
    `Online and up to date.${b && b.available && b.last_backup ? ` Backed up ${whenText(b.last_backup)}.` : ""}`, see("", "View home"));
}

// byName puts numbered names in order: Room 2 before Room 10.
const byName = (a, b) => a.name.localeCompare(b.name, undefined, { numeric: true });

// category is which of the four counts on the overview a state belongs to.
const category = (s) => s.level === "bad" && s.icon === "offline" ? "offline" : s.level === "info" ? "updates" : s.level === "ok" || s.level === "busy" ? "ok" : "fix";
const needsLook = (s) => category(s) !== "ok";
const byState = (list) => list.map((i) => ({ i, s: homeState(i) })).sort((a, b) => a.s.rank - b.s.rank || byName(a.i, b.i));
const homesOf = (gid) => S.instances.filter((i) => gid === "none" ? !groupName(i.group) : i.group === gid);
const matches = (i, q) => !q || i.name.toLowerCase().includes(q) || groupName(i.group).toLowerCase().includes(q);
const filterText = (key) => (S.filters[key] || "").trim().toLowerCase();
const filterBox = (key, label) => `<label class="fbox">${ic("magnify", "s")}<input id="f-${key}" data-bwignore data-filter="${key}" type="search" autocomplete="off" placeholder="${esc(label)}" aria-label="${esc(label)}" value="${esc(S.filters[key] || "")}"></label>`;
const noMatch = (q) => `<div class="card"><div class="nomatch">No home or customer matches "${esc(q)}".</div></div>`;

// gotoBtn leads to a part of a home's page.
const gotoBtn = (i, a, cls) => `<a class="btn ${cls}" href="#/instance/${encodeURIComponent(i.id)}" data-a="goto" data-id="${esc(i.id)}" data-to="${a.to || ""}">${esc(a.label)}</a>`;
const actionBtn = (i, s, cls) => s.action.backup ? `<button class="btn ${cls}" data-a="backup" data-id="${esc(i.id)}">${esc(s.action.label)}</button>` : gotoBtn(i, s.action, cls);
const menuBtn = (i) => `<button class="icon-btn" data-a="row-menu" data-id="${esc(i.id)}" aria-label="Actions for ${esc(i.name)}" aria-haspopup="menu">${ic("dots")}</button>`;

// homeRow is a home on one line.
function homeRow({ i, s }, withCustomer = true) {
  const st = i.status;
  const h = healthSummary(i);
  const meta = [
    withCustomer && groupName(i.group),
    st && st.version && !st.not_running ? `Home Assistant ${st.version}` : "",
    st && st.backup.available && st.backup.last_backup ? `backed up ${whenText(st.backup.last_backup)}` : "",
    h && h.level !== "ok" && s.level !== "warn" ? h.text : "",
    !isCustomer() && i.mode ? MODE_LABEL[i.mode] || i.mode : "",
    !i.online && i.last_ok ? `seen ${whenText(i.last_ok)}` : "",
  ].filter(Boolean).join(" · ");
  return `<div class="hrow"><a class="main" href="#/instance/${encodeURIComponent(i.id)}">${house(s, 36)}<span class="txt"><span class="t1">${esc(i.name)}</span><span class="t2">${esc(sentence(meta))}</span>${workBar(i)}${outcomeLine(i)}</span>
    <span class="state lv-${s.level}">${esc(s.short)}</span></a>${menuBtn(i)}</div>`;
}

// homeList keeps a long list short: the homes that need something are shown,
// the ones that are fine are folded away.
function homeList(list, key, withCustomer = true, open = false) {
  const items = byState(list);
  const fine = items.filter((x) => x.s.level === "ok");
  if (open || items.length <= 8 || !fine.length) return `<div class="card">${items.map((x) => homeRow(x, withCustomer)).join("")}</div>`;
  const rest = items.filter((x) => x.s.level !== "ok");
  return `<div class="card">${rest.map((x) => homeRow(x, withCustomer)).join("")}
    <details class="fold" data-key="${esc(key)}" ${S.open.has(key) ? "open" : ""}><summary>${house({ level: "ok", icon: "check" }, 36)}<span class="txt">${plural(fine.length, "home")} working fine</span><span class="chev">${ic("chevron")}</span></summary>
      ${fine.map((x) => homeRow(x, withCustomer)).join("")}</details></div>`;
}

// custSwitch chooses the customer a page shows. count, when given, is how many
// of a customer's homes the page is about.
function custSwitch(count) {
  if (isCustomer() || !S.groups.length) return "";
  const loose = homesOf("none");
  const options = [["", "All customers", S.instances], ...[...S.groups].sort(byName).map((g) => [g.id, g.name, homesOf(g.id)]),
    ...(loose.length || S.cust === "none" ? [["none", "Without a customer", loose]] : [])];
  return `<div class="custswitch"><label for="f-cust">Customer</label><select id="f-cust" class="select">${options.map(([v, label, homes]) =>
    `<option value="${esc(v)}" ${v === S.cust ? "selected" : ""}>${esc(label)}${count ? ` (${count(homes)})` : ""}</option>`).join("")}</select></div>`;
}

// ---- overview ------------------------------------------------------------------------

function emptyFleet() {
  if (!canAdd()) return `<div class="page narrow"><div class="card"><h2>No homes yet</h2>
    <div class="card-content"><p class="muted">No Home Assistant has been shared with you yet. Ask an admin to give you access.</p></div></div></div>`;
  return `<div class="page narrow"><div class="card"><h2>No homes yet</h2>
    <div class="card-content"><p class="muted">Add your first Home Assistant. A short guide walks you through it.</p></div>
    <div class="card-actions">${isAdmin() ? `<a class="btn plain" href="#/customers">Customers</a>` : "<span></span>"}<div class="right"><button class="btn filled" data-a="add">${ic("plus", "xs")}Add a home</button></div></div></div></div>`;
}

const dateLine = (time) => new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" }) +
  (time ? `, ${new Date().toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}` : "");

function overviewPage() {
  if (!S.instances.length) return emptyFleet();
  const homes = byState(custHomes()), one = custOn();
  const n = { offline: 0, fix: 0, updates: 0, ok: 0 };
  for (const x of homes) n[category(x.s)]++;
  // Every home with updates, also one that has something else to look at.
  const withUpdates = homes.filter((x) => updatesOf(x.i).length).length;
  const need = homes.length - n.ok, total = homes.length;
  const name = sentence(S.me.user.username);
  const title = !total ? "No homes yet" : !need ? (total === 1 ? "Your home is fine" : `All ${total} homes are fine`) : `${word(need)} ${need === 1 ? "home needs" : "homes need"} a look`;
  const lead = !total ? "" : !need ? "Nothing needs you right now." :
    `${n.offline ? `${word(n.offline)} ${n.offline === 1 ? "is" : "are"} offline right now. ` : ""}${n.ok ? `The other ${n.ok === 1 ? "one" : word(n.ok).toLowerCase()} of your ${total} homes ${n.ok === 1 ? "is" : "are"} fine.` : ""}`;
  const some = homes.some((x) => can(x.i, "update"));
  const tile = (key, level, icon, count, label) => `<button type="button" class="tile ${level}" data-a="tile" data-tile="${key}" aria-pressed="${S.tile === key}">${house({ level, icon }, 48)}<span><b>${count}</b><span>${label}</span></span></button>`;
  const q = filterText("overview");
  let body;
  if (q || S.tile) {
    const inTile = (x) => !S.tile || (S.tile === "updates" ? updatesOf(x.i).length > 0 : category(x.s) === S.tile);
    const list = homes.filter((x) => matches(x.i, q) && inTile(x));
    const groups = q && !S.tile && !one ? S.groups.filter((g) => g.name.toLowerCase().includes(q)) : [];
    body = (groups.length ? `<div class="card">${groups.map(customerRow).join("")}</div>` : "") +
      (list.length ? homeList(list.map((x) => x.i), "ov-match", true, true) : groups.length ? "" : q ? noMatch(q) : `<div class="card"><div class="nomatch">No home is in this group now.</div></div>`);
  } else {
    body = attention(homes) + (one ? oneCustomerSection(one) : customersSection());
  }
  return `<div class="page">
    <div class="phead"><div><p class="eyebrow">${esc(dateLine(true))}</p><h1>${esc(title)}, ${esc(name)}</h1><p class="lead">${esc(lead)}</p></div>
      <div class="actions">
        ${some ? `<button class="btn outlined" data-a="check-all">${ic("refresh", "s")}Check all now</button>` : ""}
        ${canAdd() ? `<button class="btn filled" data-a="add">${ic("plus", "s")}Add a home</button>` : ""}
        ${some ? `<button class="icon-btn ring" data-a="more-homes" aria-label="Back up or restart several homes" title="Back up or restart several homes" aria-haspopup="menu">${ic("dots")}</button>` : ""}
      </div></div>
    <div class="tiles" role="group" aria-label="Show homes by status">
      ${tile("offline", "bad", "offline", n.offline, "offline")}
      ${tile("fix", "warn", "plug", n.fix, "to fix")}
      ${tile("updates", "info", "up", withUpdates, "with updates")}
      ${tile("ok", "ok", "check", n.ok, "all good")}
    </div>
    ${custSwitch()}
    ${total > 6 ? filterBox("overview", "Search homes and customers") : ""}
    ${body}
  </div>`;
}

// attention lists what needs doing, most urgent first, and what is going on.
function attention(homes) {
  const list = homes.filter((x) => needsLook(x.s));
  const busy = homes.filter((x) => x.s.level === "busy");
  const done = homes.filter((x) => x.i.outcome && x.i.outcome.ok && x.s.level !== "busy" && !needsLook(x.s));
  const going = busy.concat(done);
  const shown = S.showAll.attention || list.length <= 10 ? list : list.slice(0, 9);
  const card = ({ i, s }, n) => `<article class="att ${s.level === "bad" ? "bad" : ""} ${n ? "fold-phone" : ""}">
    <div class="att-head">${house(s, 60)}<div><h3><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h3><p class="who">${esc(groupName(i.group) || (S.groups.length ? "No customer" : ""))}</p><p class="what phone-only lv-${s.level}">${esc(s.head)}</p></div><span class="go">${ic("arrow")}</span></div>
    <div class="att-body"><p class="what wide-only lv-${s.level}">${esc(s.head)}</p><p class="clamp">${esc(s.text)}</p>${actionBtn(i, s, s.level === "bad" ? "filled" : "outlined")}</div></article>`;
  return (list.length ? `<div class="section-h"><div><h2>Needs attention</h2><p>Most urgent first</p></div></div>
    <div class="grid">${shown.map(card).join("")}</div>
    ${list.length > shown.length ? `<div><button class="btn outlined" data-a="show-all" data-key="attention">Show all ${list.length}</button></div>` : ""}` : "") +
    (going.length ? `<div class="section-h"><div><h2>${busy.length ? "In progress" : "Just finished"}</h2></div></div><div class="card">${going.map((x) => homeRow(x)).join("")}</div>` : "");
}

// ---- customers -----------------------------------------------------------------------

// customerList is every customer with its homes, problems first.
function customerList() {
  return S.groups.map((g) => ({ g, homes: byState(homesOf(g.id)) }))
    .sort((a, b) => (a.homes.length ? a.homes[0].s.rank : 9) - (b.homes.length ? b.homes[0].s.rank : 9) || byName(a.g, b.g));
}

function customerChip(homes) {
  const off = homes.filter((x) => category(x.s) === "offline").length;
  const check = homes.filter((x) => needsLook(x.s)).length;
  if (off) return `<span class="chip bad">${off} offline</span>`;
  if (check) return `<span class="chip warn">${check} to check</span>`;
  return homes.length ? `<span class="chip ok">${ic("check", "xs")}All good</span>` : `<span class="chip">No homes yet</span>`;
}

// shortName leaves out the customer's name in front of a home's name, as in
// "Kestrel Logistics - Head office" on Kestrel Logistics' own card.
function shortName(name, customer) {
  const m = /^(.+?)\s*(?:\s[-\u2013\u2014|]|:|\u00b7)\s+(.+)$/.exec(name);
  if (!m) return name;
  const words = (s) => s.toLowerCase().split(/\s+/).filter(Boolean);
  const before = words(m[1]), of = words(customer);
  return before[0] === of[0] && before.every((w) => of.includes(w)) ? m[2] : name;
}

function customerCard({ g, homes }) {
  let shown = [...homes];
  if (shown.length > 8) shown = shown.slice(0, 8);
  else shown.sort((a, b) => byName(a.i, b.i));
  const more = homes.length - shown.length;
  const href = `#/customers/${encodeURIComponent(g.id)}`;
  return `<article class="cust">
    <div class="cust-h"><div><h3><a href="${href}">${esc(g.name)}</a></h3><p>${plural(homes.length, "home")}</p></div>${customerChip(homes)}</div>
    ${homes.length ? `<div class="houses">${shown.map(({ i, s }) => `<a class="hs" href="#/instance/${encodeURIComponent(i.id)}"><span class="hs-pic">${house(s, 50)}</span><b title="${esc(i.name)}">${esc(shortName(i.name, g.name))}</b><span class="s lv-${s.level}">${esc(s.short)}</span></a>`).join("")}</div>` : ""}
    <div class="cust-foot"><a href="${href}" aria-label="Open ${esc(g.name)}">Open ${ic("arrow", "s")}</a>${more ? `<span class="muted small">+${more} more</span>` : ""}</div>
  </article>`;
}

function customerRow(g) {
  const homes = byState(homesOf(g.id));
  return `<div class="hrow"><a class="main" href="#/customers/${encodeURIComponent(g.id)}">${house(homes.length ? homes[0].s : { level: "wait", icon: "wait" }, 36)}
    <span class="txt"><span class="t1">${esc(g.name)}</span><span class="t2">${plural(homes.length, "home")}</span></span>${customerChip(homes)}</a></div>`;
}

// customerCards shows cards for the customers that need something. With many
// customers the others take one line each.
function customerCards(list, key) {
  const many = list.length > 6;
  const quiet = (x) => !x.homes.some((h) => needsLook(h.s) || h.s.level === "busy");
  let cards = many ? list.filter((x) => !quiet(x)) : list;
  const rows = many ? list.filter(quiet) : [];
  const total = cards.length;
  if (!S.showAll[key] && cards.length > 10) cards = cards.slice(0, 9);
  const add = isAdmin() ? `<button type="button" class="add-card" data-u="g-add">${ic("plus")}Add a customer<span>Then connect their first home</span></button>` : "";
  return `${cards.length || (add && !many) ? `<div class="grid">${cards.map(customerCard).join("")}${many ? "" : add}</div>` : ""}
    ${total > cards.length ? `<div><button class="btn outlined" data-a="show-all" data-key="${esc(key)}">Show all ${total}</button></div>` : ""}
    ${rows.length ? `<div class="card">${rows.map((x) => customerRow(x.g)).join("")}</div>` : ""}
    ${many && add ? `<div><button class="btn outlined" data-u="g-add">${ic("plus", "s")}Add a customer</button></div>` : ""}`;
}

// oneCustomerSection takes its place when one customer is chosen.
function oneCustomerSection(id) {
  const homes = homesOf(id);
  return `<div class="section-h"><div><h2>${id === "none" ? "Homes without a customer" : `${esc(groupName(id))}'s homes`}</h2></div><a class="btn plain" href="#/customers/${encodeURIComponent(id)}">Open customer page</a></div>
    ${homes.length ? homeList(homes, "ov-one", false, true) : `<div class="card"><div class="empty">No homes yet.</div></div>`}`;
}

// customersSection is the part of the overview below what needs attention.
function customersSection() {
  if (!S.groups.length) return `<div class="section-h"><div><h2>All homes</h2></div>${isAdmin() ? `<button class="btn plain" data-u="g-add">${ic("plus", "s")}Add a customer</button>` : ""}</div>${homeList(S.instances, "ov-all")}`;
  const loose = homesOf("none");
  return `<div class="section-h" id="customers"><div><h2>Customers</h2><p>${plural(S.groups.length, "customer")}, ${plural(S.instances.length, "home")}. Each house is one Home Assistant.</p></div></div>
    ${customerCards(customerList(), "ov-customers")}
    ${loose.length ? `<div class="section-h"><div><h2>Without a customer</h2></div></div>${homeList(loose, "ov-loose", false)}` : ""}`;
}

function customersPage() {
  const q = filterText("customers");
  const list = customerList().filter((x) => !q || x.g.name.toLowerCase().includes(q) || x.homes.some((h) => h.i.name.toLowerCase().includes(q)));
  const loose = homesOf("none").filter((i) => matches(i, q));
  let body;
  if (!S.groups.length) {
    body = `<div class="card"><h2>No customers yet</h2><div class="card-content"><p class="muted">A customer bundles homes. Their own people can get a sign-in that shows only those homes.</p></div>
      ${isAdmin() ? `<div class="card-actions"><span></span><div class="right"><button class="btn filled" data-u="g-add">${ic("plus", "xs")}Add a customer</button></div></div>` : ""}</div>${loose.length ? `<div class="section-h"><div><h2>Homes</h2></div></div>${homeList(loose, "cu-loose", false)}` : ""}`;
  } else {
    body = `${list.length ? customerCards(list, "cu-all") : loose.length ? "" : noMatch(q)}
      ${loose.length ? `<div class="section-h"><div><h2>Without a customer</h2></div></div>${homeList(loose, "cu-loose", false)}` : ""}`;
  }
  return `<div class="page">
    <div class="phead"><div><h1>Customers</h1><p class="lead">${plural(S.groups.length, "customer")}, ${plural(S.instances.length, "home")}.</p></div>
      <div class="actions">${isAdmin() && S.groups.length ? `<button class="btn filled" data-u="g-add">${ic("plus", "s")}Add a customer</button>` : ""}</div></div>
    ${S.groups.length > 3 || S.instances.length > 8 ? filterBox("customers", "Search customers and homes") : ""}
    ${body}</div>`;
}

// crumbs is the path above a title, without the page itself. A phone shows the
// last step only, as a way back.
const crumbs = (...links) => `<nav class="crumbs" aria-label="Breadcrumb"><ol>${links.map(([href, label]) => `<li><a href="${href}">${esc(label)}</a></li>`).join("")}</ol></nav>`;
function homeCrumbs(i) {
  if (isCustomer()) return crumbs(["#/fleet", "My homes"]);
  const g = S.groups.find((x) => x.id === i.group);
  if (!g && !S.groups.length) return crumbs(["#/fleet", "Overview"]);
  return crumbs(["#/customers", "Customers"], g ? [`#/customers/${encodeURIComponent(g.id)}`, g.name] : ["#/customers/none", "Without a customer"]);
}

// homeCard is a home on its customer's page.
function homeCard({ i, s }) {
  const st = i.status;
  const disk = diskPct(i);
  const backup = st && st.backup.available ? (st.backup.last_backup ? ago(st.backup.last_backup) : "None yet") : "–";
  const why = !canOpenThrough(i) && !haURL(i) ? openWhy(i) : null;
  return `<article class="hcard">
    <div class="band ${s.level}">${house(s, 62)}<div><h3><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h3><p class="lv-${s.level}">${esc(s.head)}</p></div>${menuBtn(i)}</div>
    <div class="hcard-body"><p>${esc(s.text)}</p>${workBar(i)}${outcomeLine(i)}
      <dl class="facts-dl"><div><dt>Connection</dt><dd>${waiting(i) ? "Not yet" : i.online ? "Online" : "Offline"}</dd></div><div><dt>Last backup</dt><dd class="${i.backup_overdue ? "err-text" : ""}">${esc(backup)}</dd></div>${disk === null ? "" : `<div><dt>Disk used</dt><dd>${disk}%</dd></div>`}</dl>
      <div class="btns">${why ? `<p class="why">${esc(why.text)} ${why.step}</p>` : ""}${actionBtn(i, s, s.level === "info" || s.level === "bad" ? "filled block" : "outlined block")}${openButton(i, "plain block")}${!canOpenThrough(i) && haURL(i) ? `<p class="why">Opens ${whereTo(haURL(i))}</p>` : ""}</div>
    </div></article>`;
}

function customerPage() {
  const none = S.custId === "none";
  const g = none ? { id: "none", name: "Without a customer" } : S.groups.find((x) => x.id === S.custId);
  if (!g) return `<div class="page narrow"><div class="card"><div class="empty">This customer no longer exists. <a href="#/customers">Back to Customers</a></div></div></div>`;
  const homes = byState(homesOf(g.id));
  if (S.custPreview && !none) {
    const ids = homes.map((x) => x.i);
    const theirs = ((S.users && S.users.users) || []).some((u) => u.role === "customer" && u.customer === g.id && u.level === "update");
    return `<div class="page" style="padding-bottom:0"><div class="banner info">${ic("eye")}<span class="grow">This is what <b>${esc(g.name)}</b>'s people see. Nothing here can be pressed.</span><a class="btn outlined" href="#/customers/${encodeURIComponent(g.id)}">Back to ${esc(g.name)}</a></div></div>
      <div inert>${myHomesPage(ids, "", theirs || g.sso_level === "update" ? "update" : "view", g)}</div>`;
  }
  const off = homes.filter((x) => category(x.s) === "offline").length, look = homes.filter((x) => needsLook(x.s) && category(x.s) !== "offline").length;
  const later = homes.filter((x) => waiting(x.i)).length;
  const lead = !homes.length ? "No homes yet." : [
    off ? `${word(off)} of ${plural(homes.length, "home")} ${off === 1 ? "is" : "are"} offline.` :
      later ? `${word(later)} of ${plural(homes.length, "home")} ${later === 1 ? "has" : "have"} not connected yet.` : homes.length === 1 ? "The home is online." : `All ${homes.length} homes are online.`,
    look ? `${word(look)} ${homes.length > 1 ? "of them " : ""}${look === 1 ? "needs" : "need"} a look.` : "",
  ].join(" ");
  const q = filterText("customer");
  const shown = homes.filter((x) => matches(x.i, q));
  const big = homes.length <= 6 ? shown : shown.filter((x) => x.s.level !== "ok").slice(0, 9);
  const fine = shown.filter((x) => !big.includes(x));
  const real = !none && isAdmin();
  return `<div class="page">
    <div class="phead stacked"><div>${crumbs(["#/customers", "Customers"])}<h1>${esc(g.name)}</h1><p class="lead">${esc(lead)}</p></div>
      <div class="actions">
        ${real ? `<a class="btn outlined" href="#/customers/${encodeURIComponent(g.id)}/preview">${ic("eye", "s")}See what they see</a>` : ""}
        ${isAdmin() || g.access === "manage" ? `<button class="btn outlined" data-a="add-home" data-group="${none ? "" : esc(g.id)}">${ic("plus", "s")}Add a home</button>` : ""}
        ${real ? `<button class="btn filled" data-u="invite-cust" data-id="${esc(g.id)}">${ic("person", "s")}Invite someone</button>
        <button class="icon-btn ring" data-a="customer-menu" data-id="${esc(g.id)}" aria-label="More for ${esc(g.name)}" aria-haspopup="menu">${ic("dots")}</button>` : ""}
      </div></div>
    ${homes.length > 6 ? filterBox("customer", "Search these homes") : ""}
    ${big.length ? `<div class="grid">${big.map(homeCard).join("")}</div>` : ""}
    ${fine.length ? `<div class="card">${fine.map((x) => homeRow(x, false)).join("")}</div>` : ""}
    ${q && !shown.length ? noMatch(q) : ""}
    ${real ? `<div class="cards">${peopleCard(g)}${customerForm(g)}</div><div class="cards">${ownForm(g)}</div>` : ""}
    ${homes.length ? happened(homes.map((x) => x.i), 8, true) : ""}
  </div>`;
}

// peopleCard: who of this customer can sign in.
function peopleCard(g) {
  const u = S.users;
  if (!u) return `<section class="card"><h2>People with access</h2><div class="empty">${loading()}</div></section>`;
  const people = u.users.filter((x) => x.role === "customer" && customerOf(x).id === g.id);
  const invites = u.invites.filter((x) => x.role === "customer" && customerOf(x).id === g.id);
  const rows = people.map((x) => `<div class="li person"><span class="initials soft">${esc(initials(x.username))}</span>
      <div class="txt"><span class="t1">${esc(x.username)}${disabledTag(x)}</span><span class="t2">${signInText(x)}</span></div>
      <div class="row-actions"><span class="small">${LEVEL_TEXT[customerOf(x).level] || ""}</span>
        ${x.managed_by_sso ? "" : `<button class="btn plain" data-u="edit" data-id="${esc(x.id)}">Change</button>`}
        <button class="icon-btn" data-u="menu" data-id="${esc(x.id)}" aria-label="More for ${esc(x.username)}" aria-haspopup="menu">${ic("dots")}</button></div></div>`).join("") +
    invites.map((iv) => `<div class="li person"><span class="avatar-ic">${ic("mail")}</span>
      <div class="txt"><span class="t1">Invite link, not used yet</span><span class="t2">Made by ${esc(iv.by)} · expires ${esc(until(iv.expires))}</span></div>
      <div class="row-actions"><span class="small">${LEVEL_TEXT[customerOf(iv).level] || ""}</span><button class="btn plain" data-u="withdraw" data-id="${esc(iv.id)}">Withdraw</button></div></div>`).join("");
  return `<section class="card"><h2>People with access</h2><div class="card-content"><p class="muted" style="margin:0">They see only ${esc(g.name)}'s homes.</p></div>
    ${rows ? `<div>${rows}</div>` : `<div class="empty">Nobody yet. Invite someone, or give their group a sign-in through single sign-on.</div>`}
    <div class="card-actions"><span class="muted">Your IT team always has access and is not listed here.</span><div class="right"><button class="btn outlined" data-u="invite-cust" data-id="${esc(g.id)}">${ic("plus", "xs")}Invite</button></div></div></section>`;
}

// draftOf is what the customer's form shows: what was typed, or what is saved.
function draftOf(g) {
  if (S.custDraft && S.custDraft.id === g.id) return S.custDraft;
  return { id: g.id, allow_open: !!g.allow_open, alert_emails: [...(g.alert_emails || [])], alert_kinds: [...(g.alert_kinds || ["offline", "backup"])], sso_group: g.sso_group || "", sso_level: g.sso_level || "view", external_id: g.external_id || "", typed: "" };
}
function readCustomerForm() {
  const f = $("#cust-form");
  if (!f) return S.custDraft;
  const g = S.groups.find((x) => x.id === f.dataset.id);
  if (!g) return null;
  const old = draftOf(g);
  return (S.custDraft = { id: g.id, allow_open: $("#c-open", f).checked, alert_emails: old.alert_emails, typed: $("#c-mail", f).value,
    alert_kinds: ["offline", "backup"].filter((k) => $("#c-al-" + k, f).checked),
    sso_group: $("#c-sso", f).value, sso_level: $("#c-level", f).value, external_id: $("#c-ext", f).value });
}

function customerForm(g) {
  const d = draftOf(g);
  const mail = S.notify && !S.notify.mail_enabled;
  const sso = S.me.sso && S.me.sso.enabled;
  return `<form class="card" id="cust-form" data-id="${esc(g.id)}" novalidate><h2>Access and alerts</h2><div class="card-content">
      <label class="check"><input type="checkbox" id="c-open" ${d.allow_open ? "checked" : ""}>Let their people open their homes</label>
      <p class="muted small" style="margin:0 0 16px">The home's owner must still allow it in the connector, and Home Assistant still asks for its own login.</p>
      <h3 style="margin:0 0 4px">Alert e-mails</h3>
      <p class="muted small" style="margin:0 0 10px">About these homes only.</p>
      ${[["offline", "Offline and back online"], ["backup", "Backups"]].map(([k, l]) => `<label class="check"><input type="checkbox" id="c-al-${k}" ${d.alert_kinds.includes(k) ? "checked" : ""}>${l}</label>`).join("")}
      ${d.alert_emails.length ? `<ul class="chips">${d.alert_emails.map((m, n) => `<li><span>${esc(m)}</span><button type="button" class="icon-btn" data-a="mail-del" data-n="${n}" aria-label="Remove ${esc(m)}">${ic("close", "s")}</button></li>`).join("")}</ul>` : ""}
      <div class="field"><div class="add-row"><input id="c-mail" autocomplete="off" data-bwignore type="email" maxlength="200" placeholder="name@example.com" aria-label="Add an e-mail address" value="${esc(d.typed)}"><button type="button" class="btn outlined" data-a="mail-add">Add</button></div>
        ${mail ? `<span class="hint warn-text">Switch on e-mail under <a href="#/settings/notifications">Settings › Notifications</a>, or nothing is sent.</span>` : ""}</div>
      <h3 style="margin:8px 0 8px">Single sign-on</h3>
      ${sso ? "" : `<p class="muted small" style="margin:0 0 10px">Single sign-on is off. Set it up under <a href="#/settings/sso">Settings › Single sign-on</a>.</p>`}
      <div class="field"><label for="c-sso">Group at the sign-in provider</label><input id="c-sso" data-bwignore maxlength="200" value="${esc(d.sso_group)}" spellcheck="false" autocomplete="off"><span class="hint">Members of this group are this customer's people. Leave empty for none.</span></div>
      <div class="field"><label for="c-level">What they may do after signing in that way</label><select id="c-level" class="select"><option value="view" ${d.sso_level !== "update" ? "selected" : ""}>Can view only</option><option value="update" ${d.sso_level === "update" ? "selected" : ""}>Can view and update</option></select></div>
      <div class="field"><label for="c-ext">External ID</label><input id="c-ext" data-bwignore maxlength="200" value="${esc(d.external_id)}" spellcheck="false" autocomplete="off"><span class="hint">This customer's ID in another system, such as your website or invoicing.</span></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>`;
}

async function saveCustomer() {
  const d = readCustomerForm();
  if (!d) return;
  const typed = d.typed.trim();
  if (typed && !addEmail()) return;
  const { allow_open, alert_emails, alert_kinds, sso_group, sso_level, external_id } = S.custDraft;
  const saved = await asked("Save who has access", "Save", () => api("PATCH", `/api/groups/${encodeURIComponent(d.id)}`, { allow_open, alert_emails, alert_kinds, sso_group: sso_group.trim(), sso_level, external_id: external_id.trim() }),
    "This changes who can sign in or who gets this customer's alerts. Confirm it's you.");
  if (!saved) return; // what was typed stays
  S.custDraft = null;
  await loadInstances();
  toast("Saved");
}

// addEmail moves the typed address to the list; false when it is not one.
function addEmail() {
  const d = readCustomerForm();
  if (!d) return false;
  const m = d.typed.trim();
  if (!m) return false;
  if (!/^[^\s@,;<>]+@[^\s@,;<>]+$/.test(m)) { toast("That is not an e-mail address."); return false; }
  if (!d.alert_emails.includes(m)) d.alert_emails = [...d.alert_emails, m];
  d.typed = "";
  return true;
}

// ownDraftOf is what the form with a customer's own rules shows.
function ownDraftOf(g) {
  if (S.ownDraft && S.ownDraft.id === g.id) return S.ownDraft;
  const n = S.notify || {};
  return { id: g.id, offline_minutes: g.offline_minutes || "", backup_days: g.backup_days || "", keep_copies: g.keep_copies || "", time_zone: g.time_zone || "",
    own: !!g.notify_kinds, kinds: g.notify_kinds || NOTIFY_KINDS.map(([k]) => k).filter((k) => (n.kinds || {})[k]) };
}
function readOwnForm() {
  const f = $("#own-form");
  if (!f) return S.ownDraft;
  return (S.ownDraft = { id: f.dataset.id, offline_minutes: $("#o-off", f).value, backup_days: $("#o-bak", f).value, keep_copies: $("#o-keep", f).value,
    time_zone: $("#o-zone", f).value, own: $("#o-own", f).checked, kinds: [...f.querySelectorAll("input[data-kind]:checked")].map((x) => x.dataset.kind) });
}

// ownForm is what a customer has that differs from everyone else.
function ownForm(g) {
  const d = ownDraftOf(g);
  const zones = Intl.supportedValuesOf ? Intl.supportedValuesOf("timeZone") : [];
  if (d.time_zone && !zones.includes(d.time_zone)) zones.unshift(d.time_zone);
  const number = (id, label, value, max) => `<div class="field"><label for="${id}">${label}</label><input id="${id}" autocomplete="off" data-bwignore type="number" min="1" max="${max}" value="${esc(value)}" placeholder="As for everyone"></div>`;
  return `<form class="card" id="own-form" data-id="${esc(g.id)}" novalidate><h2>Rules for this customer</h2><div class="card-content">
      <p class="muted small" style="margin:0 0 12px">Leave a field empty to do as for everyone.</p>
      ${number("o-off", "Tell that a home is offline after (minutes)", d.offline_minutes, 1440)}
      ${number("o-bak", "Warn when the last backup is older than (days)", d.backup_days, 90)}
      ${number("o-keep", "Backup copies to keep per home", d.keep_copies, 50)}
      <div class="field"><label for="o-zone">Time zone</label><select id="o-zone" class="select"><option value="">As for everyone</option>${zones.map((z) => `<option value="${esc(z)}" ${z === d.time_zone ? "selected" : ""}>${esc(z)}</option>`).join("")}</select>
        <span class="hint">For the days in the history and the dates in your weekly summary.</span></div>
      <label class="check"><input type="checkbox" id="o-own" ${d.own ? "checked" : ""}>Choose what your team is told of these homes</label>
      <div class="nt-fields ${d.own ? "" : "off"}">${NOTIFY_KINDS.filter(([k]) => k !== "security").map(([k, l]) => `<label class="check"><input type="checkbox" data-kind="${k}" ${d.kinds.includes(k) ? "checked" : ""}>${l}</label>`).join("")}
        <p class="muted small" style="margin:0">Sign-in problems and account changes follow <a href="#/settings/notifications">Settings › Notifications</a>.</p></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>`;
}

async function saveOwn() {
  const d = readOwnForm();
  const g = d && S.groups.find((x) => x.id === d.id);
  if (!g) return;
  const keep = +d.keep_copies || 0;
  const drop = keep ? homesOf(g.id).reduce((n, i) => n + copiesDropped(i.copies || [], keep), 0) : 0;
  if (drop && !(await confirmDialog("Remove older copies?", `Keeping ${keep} per home removes ${drop} older cop${drop === 1 ? "y" : "ies"} of ${esc(g.name)}'s homes now.`, "Remove", true))) return;
  const body = { offline_minutes: +d.offline_minutes || 0, backup_days: +d.backup_days || 0, keep_copies: keep, time_zone: d.time_zone,
    notify_kinds: { own: d.own, kinds: d.kinds } };
  const saved = await asked("Save these rules", "Save", () => api("PATCH", `/api/groups/${encodeURIComponent(g.id)}`, body),
    "Fewer copies to keep removes some for good. Confirm it's you.");
  if (!saved) return;
  S.ownDraft = null;
  await loadInstances();
  toast("Saved");
}

// exportCustomer downloads what is held of one customer.
function exportCustomer(id) {
  const g = S.groups.find((x) => x.id === id);
  if (!g) return;
  const d = openDialog(`Export ${esc(g.name)}`, `<p class="muted" style="margin-top:0">A ZIP file with this customer's settings, people, homes, history, activity and the list of backup copies.</p>
    <label class="check"><input type="checkbox" id="ex-copies">Include the backup copies themselves</label>
    <p class="muted small">Copies can be large, and hold passwords. Keep the file somewhere safe.</p>`,
    `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">Export</button>`);
  d.actions.querySelector("[data-x=cancel]").onclick = closeDialog;
  d.actions.querySelector("[data-x=ok]").onclick = async () => {
    const copies = $("#ex-copies").checked;
    closeDialog();
    try {
      if (!(await confirmItsYou(`Export ${esc(g.name)}`, "The file holds this customer's data. Confirm it's you.", "Export"))) return;
    } catch (err) { toast(err.message); return; }
    const a = document.createElement("a");
    a.href = `/api/groups/${encodeURIComponent(id)}/export${copies ? "?copies=1" : ""}`;
    a.download = "";
    a.click();
  };
}

// removeCustomerDialog resolves to {erase}, or null.
function removeCustomerDialog(g) {
  return new Promise((resolve) => {
    const d = openDialog(`Remove ${esc(g.name)}?`, `<p style="margin-top:0">Its people's accounts and invite links are removed, and so are rights given to your team on this customer. Its homes stay, without a customer.</p>
      <label class="check"><input type="checkbox" id="rc-erase">Also remove its homes, backup copies, history and activity</label>
      <div id="rc-sure" hidden><p class="warn-text">This cannot be undone. The security log and backups of ${brandHtml()} you downloaded before still hold some of it.</p>
        <div class="field"><label for="rc-name">Type ${esc(g.name)} to confirm</label><input id="rc-name" autocomplete="off" data-bwignore spellcheck="false"></div></div>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn danger" data-x="ok">Remove</button>`, () => resolve(null));
    const go = d.actions.querySelector("[data-x=ok]");
    const sync = () => {
      const erase = $("#rc-erase").checked;
      $("#rc-sure").hidden = !erase;
      go.disabled = erase && $("#rc-name").value.trim() !== g.name;
    };
    d.body.addEventListener("input", sync);
    d.body.addEventListener("change", sync);
    const done = (v) => { resolve(v); closeDialog(); };
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    go.onclick = () => done({ erase: $("#rc-erase").checked });
  });
}

// ---- the customer's own view ---------------------------------------------------------

// happened is the latest events of these homes.
function happened(homes, max, withUser) {
  const ids = new Set(homes.map((i) => i.id));
  const list = S.events.filter((e) => ids.has(e.instance_id)).slice(0, max);
  return `<section class="card"><h2>What happened lately</h2>${list.length ? list.map((e) => `<div class="li short"><div class="txt"><span class="when">${esc(stamp(e.at))}</span><span class="t1">${esc(e.instance ? `${e.instance}: ` : "")}${esc(e.text)}</span>${withUser && e.user ? `<span class="t2">${esc(e.user)}</span>` : ""}</div></div>`).join("") : `<div class="empty">${noEvents("Nothing yet.")}</div>`}
    ${list.length ? `<div class="card-actions"><span></span><div class="right"><a class="btn plain" href="#/activity">Show more</a></div></div>` : ""}</section>`;
}

// myHomesPage is what a customer's own people see. An admin can look at it
// for one customer (preview), where nothing can be pressed.
function myHomesPage(list, name, level, preview) {
  const homes = byState(list);
  const off = homes.filter((x) => category(x.s) === "offline");
  const mayUpdate = level === "update";
  const inAll = (l) => andList(l.slice(0, 3).map((x) => x.i.name)) + (l.length > 3 ? " and more" : "");
  // Not those where an installation runs: their card says so.
  const ups = homes.filter((x) => x.i.status && !x.i.status.not_running && !installing(x.i) && x.i.status.updates.some((u) => u.can_install));
  // Those whose owner lets HassFleet install them.
  const allowed = ups.filter((x) => !denies(x.i, "install"));
  const look = homes.filter((x) => x.s.level === "warn" || (x.s.level === "bad" && category(x.s) !== "offline"));
  // An account made by single sign-on may be named after its e-mail address.
  const hello = `Hello${name ? ` ${sentence(name.split("@")[0])}` : ""}. `;
  const later = homes.filter((x) => waiting(x.i)).length;
  const title = hello + (!homes.length ? "No homes yet." : off.length ? (off.length === 1 ? `${off[0].i.name} is offline.` : `${off.length} of your homes are offline.`) :
    later === homes.length ? (later === 1 ? "Your home is being set up." : "Your homes are being set up.") : later ? "Your connected homes are online." : homes.length === 1 ? "Your home is online." : "All your homes are online.");
  const lead = [
    ups.length ? (mayUpdate && allowed.length ? `You can install updates in ${inAll(allowed)}.` : `Updates are ready in ${inAll(ups)}.`) : "",
    look.length ? `There is ${ups.length ? "also " : ""}something to look at in ${inAll(look)}.` : "",
    !homes.length ? "Your IT team adds them." : !ups.length && !look.length && !off.length ? "There is nothing you need to do." : "",
  ].filter(Boolean).join(" ");
  const q = preview ? "" : filterText("mine");
  const shown = homes.filter((x) => matches(x.i, q));
  // Many homes: cards for the most urgent ones, one line for each of the rest.
  const big = homes.length <= 6 ? shown : shown.filter((x) => x.s.level !== "ok").slice(0, 6);
  const fine = shown.filter((x) => !big.includes(x));
  const card = ({ i, s }) => {
    // Also next to something else to look at: the headline offers it.
    const install = mayUpdate && !denies(i, "install") && (s.level === "info" || s.level === "warn") && !i.status.not_running && i.status.updates.some((u) => u.can_install && !u.in_progress);
    // In the preview, what an admin can open is what they can when it is allowed for them.
    const open = preview ? !!preview.allow_open && canOpenThrough(i) : canOpenThrough(i);
    const why = preview || open ? null : openWhy(i);
    const starting = !!S.starting[i.id];
    return `<article class="home-wide ${s.level}">${house(s, 80)}
      <div class="mid"><h2><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h2><p class="what lv-${s.level}">${esc(s.head)}</p><p>${esc(s.level !== "warn" ? s.text : `${/[.!?]$/.test(s.text) ? s.text : `${s.text}.`} Your IT team can see this too.`)}</p>${workBar(i)}${outcomeLine(i)}</div>
      <div class="side">
        ${install || starting ? `<button class="btn filled block${starting ? " working" : ""}" data-a="install" data-id="${esc(i.id)}" ${i.online && !starting ? "" : "disabled"}>${starting ? `${SPIN}Starting…` : `${ic("up", "s")}Install updates`}</button>` : ""}
        ${canAcceptNow(i) && !preview ? warningButton(i, "outlined block") : ""}
        ${gotoBtn(i, { to: s.action.to, label: install ? "See what changes" : "View details" }, install ? "plain block" : "outlined block")}
        ${open ? `<button class="btn plain block" data-a="open-through" data-id="${esc(i.id)}">${ic("open", "xs")}Open Home Assistant</button>` : why ? `<p class="why">${esc(why.text)} ${why.step}</p>` : ""}
      </div></article>`;
  };
  return `<div class="page">
    <div class="phead"><div><p class="eyebrow">${esc(dateLine(false))}</p><h1>${esc(title)}</h1><p class="lead">${esc(lead)}</p></div></div>
    <div class="view-grid">
      <div class="stack">
        ${homes.length > 6 && !preview ? filterBox("mine", "Search your homes") : ""}
        ${big.map(card).join("")}
        ${fine.length ? `<div class="card">${fine.map((x) => homeRow(x, false)).join("")}</div>` : ""}
        ${q && !shown.length ? `<div class="card"><div class="nomatch">No home matches "${esc(q)}".</div></div>` : ""}
      </div>
      <div class="stack">
        ${preview ? `<section class="card"><h2>What happened lately</h2><div class="empty">Their own history shows here, without staff names or addresses.</div></section>` : happened(list, 4, false)}
        ${helpPanel()}
      </div>
    </div></div>`;
}

// helpPanel says who a customer's people ask, with the contact an admin set.
function helpPanel() {
  const c = S.me.support || {};
  const rows = [
    c.name ? `<li><b>${esc(c.name)}</b></li>` : "",
    c.phone ? `<li>Phone <a href="${esc(telHref(c.phone))}">${esc(c.phone)}</a></li>` : "",
    c.email ? `<li>E-mail <a href="${esc(mailHref(c.email))}">${esc(c.email)}</a></li>` : "",
  ].join("");
  return `<section class="help"><h2>Need a hand?</h2><p>Your IT team looks after these homes with you. Get in touch with them for help, or to add or remove people.</p>${rows ? `<ul>${rows}</ul>` : ""}</section>`;
}

function updatesCard(i, titlePrefix) {
  const st = i.status;
  const unpicked = S.pickedUpdates[i.id] || new Set();
  const title = `${titlePrefix ? esc(withCust(i)) + " · " : ""}Updates`;
  const onPage = titlePrefix === undefined; // the home's own page has a heading with its house
  if (!st) {
    return `<section class="card wide"><h2>${title}</h2><div class="empty">${i.online ? "Reading status…" : waiting(i) ? "Shown once the home has connected." : "Shown again when the home is online."}</div></section>`;
  }
  if (st.not_running) {
    return `<section class="card wide"><h2>${title}</h2><div class="empty">Shown when Home Assistant is running.</div></section>`;
  }
  const starting = !!S.starting[i.id];
  const busy = starting || installing(i);
  const ended = !busy && i.outcome && i.outcome.kind === "update" ? i.outcome : null;
  // What this installation already put in place, each with its check mark.
  const installed = (i.run || []).filter((r) => r.done && !st.updates.some((u) => u.entity_id === r.entity_id)).map((r) => `
    <div class="li">${mark(true, sinceOf(`${i.id}|${r.entity_id}|${r.latest}`, true))}<div class="txt"><div class="t1">${esc(r.title)} ${esc(r.latest || "")}</div><div class="t2">Installed</div></div></div>`).join("");
  if (!st.updates.length) {
    if (busy) {
      return `<section class="card wide"><h2>${title}</h2>${installed}<div class="li short"><span class="avatar-ic">${busyIcon("up")}</span><div class="txt"><div class="t1">Finishing…</div>${workBar(i)}</div></div></section>`;
    }
    return `<section class="card wide"><h2>${title}</h2>${ended ? outcomeBanner(i) : ""}<div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">Everything is up to date</div><div class="t2">Checked ${esc(whenText(st.checked_at))}</div></div></div></section>`;
  }
  const iconFor = { core: "chip", os: "fleet", supervisor: "fleet", app: "pkg", other: "puzzle" };
  const kindLabel = { core: "Core", os: "Operating system", supervisor: "Supervisor", app: "App", other: "Integration or device" };
  const notes = (u) => (u.release_url && /^https:\/\//.test(u.release_url) ? ` · <a ${outLink(i, u.release_url, "note")}>release notes</a> (${esc(destOf(u.release_url))})` : "");
  const here = st.updates.filter((u) => u.can_install), there = st.updates.filter((u) => !u.can_install);
  // Why nothing can be installed right now, said next to the button.
  const wait = !i.online ? "They can be installed when the home is back online." : i.restarting ? "They can be installed after the restart." : backupRunning(i) ? "They can be installed when the backup is done." : "";
  const stale = !i.online || !!i.last_error;
  const items = here.map((u) => {
    const ran = (i.run || []).find((r) => r.entity_id === u.entity_id);
    const queued = !u.in_progress && !!ran && !ran.done && !ran.failed;
    const failed = !u.in_progress && (ran ? ran.failed : ended && (ended.failed || []).includes(u.entity_id));
    const error = ran ? ran : ((ended && ended.errors) || []).find((e) => e.entity_id === u.entity_id);
    // Not part of the installation that runs: not ticked, as if it were.
    const left = !!i.updating && (i.run || []).length > 0 && !queued && !u.in_progress;
    // One that HassFleet stopped following is shown, but no longer moves.
    const still = stale || !!i.stalled;
    const icon = u.in_progress && !still ? `<span class="avatar-ic">${busyIcon("up")}</span>`
      : failed ? `<span class="avatar-ic red">${ic("alert")}</span>`
      : `<span class="avatar-ic ${u.kind === "core" || u.kind === "os" ? "blue" : ""}">${ic(iconFor[u.kind] || "puzzle")}</span>`;
    const state = u.in_progress ? ` · <b>installing…${typeof u.percent === "number" ? ` ${u.percent}%` : ""}</b>${stale ? " · not answering right now" : ""}`
      : queued ? " · waiting its turn" : failed ? ` · <b class="err-text">did not install</b>` : "";
    const waits = u.marketplace && st.marketplace_accepted === false ? ` · <b class="warn-text">Marketplace warning not accepted</b>` : "";
    return `
    <label class="li">
      <input type="checkbox" data-a="pick" data-id="${esc(i.id)}" data-e="${esc(u.entity_id)}" ${left || unpicked.has(u.entity_id) ? "" : "checked"} ${u.in_progress || queued || left || !i.online ? "disabled" : ""} aria-label="Select ${esc(u.title)}">
      ${icon}
      <div class="txt"><div class="t1">${esc(u.title)} ${esc(u.latest)}</div>
        <div class="t2">${esc(kindLabel[u.kind] || "")} · installed ${esc(u.installed || "?")}${u.kind === "os" ? " · reboots" : ""}${state}${waits}${notes(u)}</div>
        ${failed && error && error.reason ? `<div class="t2 err-text">Reason: ${esc(error.reason)}</div>` : ""}
        ${u.in_progress ? bar(barKey(i, u), `Installing ${u.title} on ${i.name}`, u.percent, still) : ""}</div>
    </label>`;
  }).join("") + installed;
  const n = here.filter((u) => !u.in_progress && !unpicked.has(u.entity_id)).length;
  const mayUpdate = can(i, "update");
  // What the owner of the home switched off in its connector.
  const noInstall = denies(i, "install"), noBackup = denies(i, "backup");
  const OFF = "Installing updates is switched off in this home's connector.";
  let block = "";
  if (there.length) {
    const devices = [];
    for (const u of there) if (u.device_url && /^https?:\/\//i.test(u.device_url) && !devices.some((d) => d.url === u.device_url)) devices.push({ url: u.device_url, name: u.device_name || "device" });
    block = `<div class="sechead">Install on the device itself (${there.length})</div>${there.map((u) => `
      <div class="li"><span class="avatar-ic">${ic(iconFor[u.kind] || "puzzle")}</span>
        <div class="txt"><div class="t1">${esc(u.title)} ${esc(u.latest)}</div>
          <div class="t2">installed ${esc(u.installed || "?")}${u.device_name ? ` · ${esc(u.device_name)}` : ""}${notes(u)}</div></div></div>`).join("")}
      <div class="card-actions"><span class="muted">${devices.length ? "" : "Home Assistant cannot install these. Install them on the device or service itself."}</span><div class="right">
        ${mayUpdate && !noInstall ? `<button class="btn plain" data-a="skip" data-id="${esc(i.id)}" ${i.online ? "" : "disabled"}>Skip ${there.length === 1 ? "this" : "these"}</button>` : ""}
        ${devices.slice(0, 3).map((d) => `<a class="btn plain" ${outLink(i, d.url, "device")}>${ic("open", "xs")}Open ${esc(d.name)} (${esc(destOf(d.url))})</a>`).join("")}
      </div></div>`;
  }
  let head = items;
  if (here.length && (!mayUpdate || noInstall)) {
    head = items.replace(/<input type="checkbox"[^>]*>/g, "") + `<div class="card-actions"><span class="muted">${mayUpdate ? OFF : `You can see these updates but not install them. Ask ${isCustomer() ? "your IT team" : "an admin"} for update rights.`}</span></div>`;
  } else if (here.length) {
    head = items + `
    <div class="card-actions">
      <div class="switch-row"><button class="switch" role="switch" aria-checked="${S.backupFirst && !noBackup}" aria-label="Back up first" data-a="backup-toggle" ${noBackup ? "disabled" : ""}></button><span>Back up first</span></div>
      ${noBackup ? `<span class="muted">Backups are switched off in this home's connector.</span>` : ""}
      ${wait && !onPage ? `<span class="muted">${wait}</span>` : ""}
      <div class="right"><button class="btn filled${starting || i.updating ? " working" : ""}" data-a="install" data-id="${esc(i.id)}" ${n && i.online && !i.not_running && !starting && !i.updating && !i.restarting && !backupRunning(i) ? "" : "disabled"}>${starting ? `${SPIN}Starting…` : i.updating ? `${SPIN}Updating…` : `${ic("up", "s")}Install ${plural(n, "update")}`}</button></div>
    </div>`;
  }
  // The sign of a failed update has the button already.
  const inSign = !!ended && (ended.errors || []).some((e) => e.needs_acceptance) && canAcceptNow(i);
  const market = inSign ? "" : marketNote(i);
  if (!onPage) return `<section class="card wide"><h2>${title}</h2>${ended ? outcomeBanner(i) : ""}${market}${head}${block}</section>`;
  const [ready, about] = busy ? [installing(i) ? "Installing updates…" : "Starting…", "Home Assistant may restart while it does. You can leave this page; it goes on by itself."]
    : ended ? [outcomeHead(ended), ended.errors ? "" : esc(ended.text)]
    : [here.length ? `${plural(here.length, "update")} ${here.length === 1 ? "is" : "are"} ready` : `${plural(there.length, "update")} to install on the device`,
      `${here.length && there.length ? `${there.length} more to install on the device. ` : ""}${i.online ? "The home is working normally. Pick a quiet moment if it has to restart." : "They can be installed when the home is back online."}`];
  const sign = ended ? mark(ended.ok, outcomeSince(i), "big") : house({ level: busy ? "busy" : "info", icon: "up" }, 60);
  return `<section class="card wide ring"><div class="ready-head">${sign}<div class="said-why"><h2>${ready}</h2>
    ${ended && ended.errors ? failedList(i, ended) : `<p>${about}</p>`}</div></div>${market}${head}${block}</section>`;
}

// problems counts open repairs plus integrations that failed to set up.
function problems(i) {
  const st = i.status;
  return st ? st.issues.length + (st.failed_entries || []).length : 0;
}

const ENTRY_STATE = { setup_retry: "Retrying setup", setup_error: "Setup failed", migration_error: "Migration failed", failed_unload: "Failed to unload" };

function repairsCard(i, titlePrefix) {
  const st = i.status;
  const title = `${titlePrefix ? esc(withCust(i)) + " · " : ""}Repairs`;
  if (!st) return `<section class="card"><h2>${title}</h2><div class="empty">No data yet.</div></section>`;
  if (!problems(i)) return `<section class="card"><h2>${title}</h2><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No repairs</div></div></div></section>`;
  const logNote = (l) => (l && l.length ? ` · ${l.length} log line${l.length === 1 ? "" : "s"}` : "");
  const row = (kind, n, icon, t1, t2) => `
    <button type="button" class="li click" data-a="repair" data-id="${esc(i.id)}" data-k="${kind}" data-n="${n}" aria-haspopup="dialog">
      <span class="avatar-ic red">${ic(icon)}</span>
      <span class="txt"><span class="t1">${esc(t1)}</span><span class="t2">${t2}</span></span>
      <span class="chev">${ic("chevron")}</span></button>`;
  const failed = (st.failed_entries || []).map((e, n) => row("entry", n, "puzzle", `${e.title || e.domain} is not working`,
    `${esc(e.domain)} · ${esc(ENTRY_STATE[e.state] || e.state)}${logNote(e.logs)}`)).join("");
  const issues = st.issues.map((is, n) => row("issue", n, "alert", is.title, `${esc(is.domain)}${is.severity ? " · " + esc(is.severity) : ""}${logNote(is.logs)}`)).join("");
  return `<section class="card"><h2>${title}</h2>${failed}${issues}
    <div class="card-actions"><span class="muted">${isCustomer() ? "Select a repair to read more. Your IT team can see these too." : "Select a repair to see what Home Assistant logged."}</span></div></section>`;
}

// repairDialog shows one repair: what is wrong, the warnings and errors Home
// Assistant logged for the integration, and links to fix it there.
function repairDialog(i, kind, n) {
  const st = i.status;
  if (!st) return;
  const p = kind === "entry" ? (st.failed_entries || [])[n] : st.issues[n];
  if (!p) return;
  const isEntry = kind === "entry";
  const title = isEntry ? `${p.title || p.domain} is not working` : p.title;
  const sub = isEntry ? `${p.domain} · ${ENTRY_STATE[p.state] || p.state}` : `${p.domain}${p.severity ? " · " + p.severity : ""}`;
  const text = isEntry ? p.reason || "" : p.description || "";
  const logs = p.logs || [];
  const base = haURL(i);
  const fixURL = base ? base + (isEntry ? `/config/integrations/integration/${encodeURIComponent(p.domain)}` : "/config/repairs") : "";
  const logsURL = base ? `${base}/config/logs?filter=${encodeURIComponent(p.domain)}` : "";
  const when = (l) => `${esc(ago(l.time))}${l.count > 1 ? ` · ${l.count}×` : ""}`;
  let logHtml;
  if (logs.length) {
    logHtml = `<div class="logs">${logs.map((l) => `
      <div class="log"><div class="lh"><span class="lvl ${/^warn/i.test(l.level) ? "w" : ""}">${esc(l.level)}</span>${when(l)}</div>
        <div class="msg">${esc(l.message)}</div>
        ${l.source ? `<div class="src">${esc(l.source)}</div>` : ""}
        ${l.exception ? `<details><summary>Traceback</summary><pre class="msg">${esc(l.exception)}</pre></details>` : ""}</div>`).join("")}</div>`;
  } else if (st.logs_read) {
    logHtml = `<p class="muted">Home Assistant logged no warnings or errors for ${esc(p.domain)} since it last started.</p>`;
  } else {
    logHtml = `<p class="muted">Update the HassFleet Connector on this home to 0.7.0 to see the log lines here.</p>`;
  }
  const d = openDialog(esc(title), `
    <div class="t2 muted">${esc(sub)}</div>
    ${text ? `<p class="desc">${esc(text)}</p>` : ""}
    ${!isEntry && p.learn_more_url && /^https:\/\//.test(p.learn_more_url) ? `<p style="margin:4px 0 0"><a ${outLink(i, p.learn_more_url, "note")}>Learn more</a> (${esc(destOf(p.learn_more_url))})</p>` : ""}
    ${isCustomer() && !logs.length ? "" : `<div class="sub">Logged by Home Assistant</div>${logHtml}`}
    ${base ? `<p class="muted small">The buttons below open ${whereTo(base)}</p>` : ""}
    ${base || isCustomer() ? "" : `<p class="muted">${can(i, "manage") ? `${brandHtml()} does not know the address of this Home Assistant. <a href="#" data-r="addr">Set it</a> to open it from here.` : `${brandHtml()} does not know the address of this Home Assistant.`}</p>`}`,
    `<button class="btn plain left" data-r="copy">${ic("copy", "xs")}Copy</button>
     ${logsURL ? `<a class="btn plain" ${outLink(i, logsURL)}>Logs</a>` : ""}
     ${fixURL ? `<a class="btn filled" ${outLink(i, fixURL)}>${ic("open", "xs")}Open in Home Assistant</a>` : ""}`);
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "copy") {
      const lines = [`${i.name}: ${title}`, sub, text].filter(Boolean);
      for (const l of logs) {
        lines.push("", `${l.level} ${fullText(l.time)}${l.count > 1 ? ` (${l.count}×)` : ""} ${l.logger}${l.source ? ` (${l.source})` : ""}`, l.message);
        if (l.exception) lines.push(l.exception);
      }
      copyText(lines.join("\n"));
      return;
    }
    if (b.dataset.r === "addr") { e.preventDefault(); closeDialog(); addressDialog(i); return; }
    closeDialog();
  });
}

// ---- instance page -------------------------------------------------------------------

function gb(n) { return n >= 100 ? `${Math.round(n)} GB` : `${(+n).toFixed(1)} GB`; }

// statusWord is the connection in a chip next to a home's name.
function statusWord(i) {
  if (waiting(i)) return ["wait", "Waiting for connector"];
  if (i.restarting) return ["busy", i.restarting.queued ? "Waiting to restart" : "Restarting"];
  if (i.backing_up && i.online) return ["busy", i.backing_up.queued ? "Waiting to back up" : "Backing up"];
  if (!i.online) return ["bad", "Offline"];
  if (i.last_error) return ["bad", "Error"];
  if (installing(i)) return ["busy", "Updating"];
  if (i.not_running) return ["busy", "Not running yet"];
  return ["ok", "Online"];
}

// subline says what a home runs on.
function subline(i) {
  const st = i.status;
  if (!st) return MODE_LABEL[i.mode] || "";
  const t = st.install_type === "Home Assistant OS" ? "Home Assistant OS" : `Home Assistant ${st.install_type}`;
  return st.machine ? `${t} · ${st.machine}` : t;
}

function instancePage() {
  const i = S.instances.find((x) => x.id === S.detailId);
  if (!i) return `<div class="page narrow"><div class="card"><div class="empty">This home no longer exists. <a href="#/fleet">Back to the overview</a></div></div></div>`;
  const st = i.status;
  const read = st && !st.not_running;
  const ups = read ? st.updates.length : null, reps = st ? problems(i) : null;
  let backup = "–";
  if (read && st.backup.available) backup = st.backup.last_backup ? ago(st.backup.last_backup) : "None";
  else if (read) backup = "Not available";
  const group = S.groups.find((g) => g.id === i.group);
  const staff = !isCustomer();
  const sub = [staff && group ? group.name : "", st ? `Checked ${whenText(st.checked_at)}` : "Not checked yet", subline(i),
    i.access !== "manage" && staff ? `you can ${i.access === "update" ? "view and update" : "view"}` : ""].filter(Boolean).join(" · ");
  const [level, label] = statusWord(i);
  const note = openNote(i);
  // Restarting on request: not to be told as a fault while it is at it.
  const away = !!i.restarting && !i.restarting.queued;
  const fact = (k, v) => `<div class="fact"><span class="fk">${k}</span><div>${v}</div></div>`;
  const h = healthSummary(i);
  const facts = `<section class="card"><div class="facts">
      ${fact("Version", st ? esc(st.version) : "–")}
      ${fact("Updates", ups === null ? "–" : ups ? `<span class="lv-info">${ups} available</span>` : "Up to date")}
      ${fact("Repairs", reps === null ? "–" : reps ? `<span class="err-text">${reps}</span>` : "None")}
      ${fact("Health", !h ? "–" : h.level === "ok" ? "Good" : `<span class="${h.level === "bad" ? "err-text" : "warn-text"}">${esc(h.text)}</span>`)}
      ${fact("Last backup", `<span class="${i.backup_overdue ? "err-text" : ""}">${esc(backup)}</span>`)}
    </div></section>`;
  const sec = (id, card) => card ? `<div id="sec-${id}">${card}</div>` : "";
  const jumps = [["updates", `Updates${ups ? ` (${ups})` : ""}`], ["repairs", `Repairs${reps ? ` (${reps})` : ""}`], ["backups", "Backups"], ["health", "Health"], ["history", "History"], staff ? ["connection", "Connection"] : null].filter(Boolean);
  const title = (extra = "") => `<div>${homeCrumbs(i)}<div class="title-row"><h1>${esc(i.name)}</h1><span class="chip ${level}">${level === "ok" ? ic("check", "xs") : ""}${label}</span>${extra}</div><p class="eyebrow" style="margin:8px 0 0">${esc(sub)}</p></div>`;
  // Until the connector connects there is nothing to show but how to connect it.
  if (waiting(i)) return `<div class="page">
    <div class="phead stacked">${title(menuBtn(i))}</div>
    ${staff ? connectCard(i) + connectionCard(i) : `<div class="banner info">${ic("info")}<span class="grow">Your IT team is still setting ${esc(i.name)} up.</span></div>`}
  </div>`;
  return `<div class="page">
    <div class="phead stacked home">${title()}
      <div class="actions">
        ${can(i, "update") ? `<button class="btn plain desk-only" data-a="refresh" data-id="${esc(i.id)}">Check now</button>` : ""}
        ${can(i, "update") && staff ? `<button class="btn outlined" data-a="restart" data-id="${esc(i.id)}" ${canRestartNow(i) ? "" : "disabled"}>${ic("restart", "s")}Restart…</button>` : ""}
        ${can(i, "update") && st && st.backup.available ? `<button class="btn outlined" data-a="backup" data-id="${esc(i.id)}" ${canBackupNow(i) ? "" : "disabled"}>${ic("backup", "s")}Back up now…</button>` : ""}
        ${openButton(i, "filled open-btn")}
        ${menuBtn(i)}
      </div></div>
    ${note ? `<p class="open-note">${note}</p>` : ""}
    <nav class="jumps" aria-label="Sections of this home">${jumps.map(([id, l]) => `<button type="button" data-a="jump" data-to="${id}">${l}</button>`).join("")}</nav>
    ${restartBanner(i)}${notRunningBanner(i)}${backupBanner(i)}${i.outcome && i.outcome.kind !== "update" ? outcomeBanner(i) : ""}
    ${i.last_error && !away ? `<div class="banner bad">${ic("alert")}<span class="grow">${esc(i.last_error)}</span></div>` : ""}
    ${st && st.warnings && st.warnings.length ? `<div class="banner">${ic("info")}<span class="grow">${esc(st.warnings.join(" "))}</span></div>` : ""}
    ${i.revoked && staff ? `<div class="banner bad">${ic("key")}<span class="grow"><b>The connection key of ${esc(i.name)} was revoked.</b> ${can(i, "manage") ? "Make a new connection key and give it to the connector." : "Someone who manages this home can make a new one."}</span>${can(i, "manage") ? `<button class="btn outlined" data-a="rekey" data-id="${esc(i.id)}">New connection key</button>` : ""}</div>` : ""}
    ${!i.online && !away && staff && !i.revoked ? `<div class="banner bad">${ic("offline")}<span class="grow"><b>${esc(i.name)} is offline.</b> Check that the machine has power and internet${i.mode === "direct" ? " and that its address still answers" : " and that the connector is running"}. What you see below was read earlier.</span></div>` : ""}
    ${facts}
    <div class="detail">
      <div class="stack">
        ${sec("updates", updatesCard(i))}
        ${sec("repairs", repairsCard(i))}
        ${sec("trends", i.status || i.online ? trendsCard(i) : "")}
        ${sec("history", instanceActivityCard(i))}
        ${sec("log", staff ? logCard(i) : "")}
      </div>
      <div class="stack">
        ${sec("backups", backupsCard(i))}
        ${sec("health", healthCard(i))}
        ${sec("open", staff ? openCard(i) : "")}
        ${sec("system", systemCard(i))}
        ${sec("connection", staff ? connectionCard(i) : "")}
      </div>
    </div></div>`;
}

// connectCard is what is left to do for a home that has never connected.
function connectCard(i) {
  const name = esc(i.name);
  return `<section class="card"><h2>${name} has not connected yet</h2><div class="card-content"><ol class="steps">
    <li><div>${i.mode === "docker" ? `Run the HassFleet Connector container next to ${name}.` : `Install the <b>HassFleet Connector</b> app on ${name}, after <a href="${ADD_REPO_LINK}" target="_blank" rel="noopener">adding its repository</a>.`}</div></li>
    <li><div>Paste its connection key into the connector and start it. ${can(i, "manage") ? "A key is shown only once: if you do not have it, make a new one with <b>New connection key</b> below." : "Someone who manages this home can make a new key."}</div></li>
    <li><div>This page fills by itself when the connector connects.</div></li>
  </ol></div></section>`;
}

// ---- trends -------------------------------------------------------------------------

const TREND_RANGES = [["7d", "7 days", 7], ["30d", "30 days", 30], ["1y", "1 year", 365]];
const DAY = 86400;
const DOWN_DAY = 300; // seconds offline before a day counts as one with an outage; a restart is shorter

function trendRange() {
  let r = null;
  try { r = localStorage.getItem("hf-trend"); } catch (_) { /* not saved */ }
  return TREND_RANGES.find((x) => x[0] === r) || TREND_RANGES[1];
}

async function loadHistory(id, poll = false) {
  const range = trendRange()[0], key = `${id} ${range}`, old = S.history;
  if (old && old.key === key && old.data && Date.now() - old.at < 60000) return;
  try { S.history = { key, at: Date.now(), data: await api("GET", `/api/instances/${encodeURIComponent(id)}/history?range=${range}`, undefined, poll) }; }
  catch (err) { if (!old || old.key !== key) S.history = { key, at: Date.now(), error: err.message }; }
}

const dayShort = (d) => d.toLocaleDateString("en-GB", { day: "numeric", month: "short" });
const dayLong = (d) => d.toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short", year: "numeric" });
const dayOf = (s) => new Date(s + "T12:00:00");
const aboutDays = (n) => n <= 1 ? "a day" : n < 14 ? `${n} days` : `${Math.floor((n + 3) / 7)} weeks`;
const onlinePct = (up, down) => up + down === 0 ? "–" : down === 0 ? "100%" : `${(Math.floor(up / (up + down) * 1000) / 10).toFixed(1)}%`;
function hoursText(sec) {
  const m = Math.max(1, Math.round(sec / 60));
  if (m < 60) return `${m} min`;
  if (m < 2880) return `${Math.floor(m / 60)} h${m % 60 ? ` ${m % 60} min` : ""}`;
  return `${Math.floor(m / 1440)} days`;
}
const barName = (b) => b.from === b.to ? dayLong(dayOf(b.from)) : `${dayShort(dayOf(b.from))} to ${dayShort(dayOf(b.to))}`;
const barState = (b) => b.up + b.down === 0 ? "none" : b.down >= DOWN_DAY ? "down" : "up";
const barText = (b) => b.up + b.down === 0 ? "Not measured" : b.down < 30 ? "Online" : `Offline ${hoursText(b.down)}`;

function trendsCard(i) {
  const range = trendRange();
  const h = S.history && S.history.key === `${i.id} ${range[0]}` ? S.history : null;
  const d = h && h.data;
  const seg = `<div class="seg" role="group" aria-label="Period">${TREND_RANGES.map(([k, l]) => `<button data-a="trend" data-range="${k}" aria-pressed="${k === range[0]}">${l}</button>`).join("")}</div>`;
  const card = (body, foot = "") => `<section class="card" id="trends"><div class="h2row"><h2>Trends</h2>${seg}</div>${body}${foot}</section>`;
  if (!d) return card(`<div class="empty">${h && h.error ? esc(h.error) : "Loading…"}</div>`);
  if (!d.since) return card(`<div class="empty">${brandHtml()} measures from now on. The first numbers are here within a few minutes.</div>`);
  const last = (k) => { const p = d.points.filter((x) => x[k] != null); return p.length ? p[p.length - 1][k] : null; };
  const disk = last("disk"), mem = last("mem");
  const row = (name, val, plot) => `<div class="ct"><div class="ct-h"><b>${name}</b><span>${val}</span></div>${plot}</div>`;
  let body = "";
  if (S.trendTable) body = trendTable(d);
  else {
    const plot = (k, label) => `<div class="plot" data-plot="${k}" tabindex="0" role="img" aria-label="${esc(label)}"></div>`;
    if (disk !== null) {
      const f = d.forecast, pct = Math.round(disk);
      const soon = f ? `${f.limit === 100 ? "full" : `${f.limit}%`} in about ${aboutDays(f.days)}` : "";
      body += row("Disk", `${pct}%${soon ? ` · <span class="${f.days <= 14 ? "warn-text" : ""}">${soon}</span>` : ""}`, plot("disk", `Disk use over ${range[1]}, now ${pct}%${soon ? `, ${soon}` : ""}`));
    }
    if (mem !== null) {
      const lo = Math.round(d.mem_low), hi = Math.round(d.mem_high), pct = Math.round(mem);
      const usual = d.mem_low == null ? "" : lo === hi ? ` · usually ${lo}%` : ` · usually ${lo} to ${hi}%`;
      body += row("Memory", pct + "%" + usual, plot("mem", `Memory use over ${range[1]}, now ${pct}%${usual}`));
    }
    const kinds = new Set(d.online.map(barState));
    const per = range[2] > 31 ? "in a week" : "in a day";
    const legend = [["down", `Offline for 5 minutes or longer ${per}`], ["none", "Not measured"]].filter(([k]) => kinds.has(k)).map(([k, l]) => `<span><i class="b ${k}"></i>${l}</span>`).join("");
    const val = onlinePct(d.up, d.down) + (d.down >= 30 ? ` · offline ${hoursText(d.down)}` : "");
    body += row("Online", val, `<div class="plot bars" data-plot="online" ${d.online.length > 60 ? "data-many" : ""} tabindex="0" role="img" aria-label="${esc(`Online over ${range[1]}: ${val}`)}"></div>${legend ? `<div class="bar-legend">${legend}</div>` : ""}`);
  }
  const notes = [];
  if (d.since > d.from + DAY) notes.push(`Measured since ${dayShort(new Date(d.since * 1000))}`);
  if (disk === null && mem === null) notes.push("disk and memory are only known on Home Assistant OS and Supervised");
  const note = notes.join("; ");
  return card(body, `<div class="card-actions"><span class="muted">${esc(note.charAt(0).toUpperCase() + note.slice(1))}</span><div class="right"><button class="btn plain" data-a="trend-table" aria-pressed="${!!S.trendTable}">${S.trendTable ? "Show charts" : "Show as table"}</button></div></div>`);
}

function trendTable(d) {
  const pad = (n) => String(n).padStart(2, "0");
  const iso = (t) => { const x = new Date(t * 1000); return `${x.getFullYear()}-${pad(x.getMonth() + 1)}-${pad(x.getDate())}`; };
  const has = (k) => d.points.some((p) => p[k] != null);
  const cols = [["disk", "Disk", (l) => l[l.length - 1]], ["mem", "Memory", (l) => l.reduce((a, b) => a + b, 0) / l.length]].filter(([k]) => has(k));
  const rows = d.online.filter((b) => b.up + b.down > 0 || d.points.some((p) => iso(p.t) >= b.from && iso(p.t) <= b.to)).reverse().map((b) => {
    const pts = d.points.filter((p) => iso(p.t) >= b.from && iso(p.t) <= b.to);
    return `<tr><td class="nw">${esc(barName(b))}</td>${cols.map(([k, , f]) => { const l = pts.map((p) => p[k]).filter((v) => v != null); return `<td>${l.length ? `${Math.round(f(l))}%` : "–"}</td>`; }).join("")}<td>${onlinePct(b.up, b.down)}</td><td class="${b.down >= DOWN_DAY ? "err-text" : ""}">${b.down >= 30 ? hoursText(b.down) : "–"}</td></tr>`;
  }).join("");
  return `<div class="trend-table"><table class="dt"><thead><tr><th>${d.online[0].from === d.online[0].to ? "Day" : "Week"}</th>${cols.map((c) => `<th>${c[1]}</th>`).join("")}<th>Online</th><th>Offline</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}

// drawTrends fills the charts, at the width they have on the page.
function drawTrends() {
  const d = S.history && S.history.data;
  if (d) document.querySelectorAll(".plot[data-plot]").forEach((el) => el.dataset.plot === "online" ? drawBars(el, d) : drawLine(el, el.dataset.plot, d));
}

function drawBars(el, d) {
  el.innerHTML = d.online.map((b) => `<i class="b ${barState(b)}"></i>`).join("") + `<div class="tip" hidden></div>`;
  const w = el.clientWidth / d.online.length;
  el.hits = d.online.map((b, n) => ({ x: (n + .5) * w, html: `<b>${barText(b)}</b><span>${barName(b)}</span>` }));
}

function drawLine(el, key, d) {
  const range = trendRange()[2], W = el.clientWidth, H = key === "disk" ? 164 : 116;
  const L = 40, R = 12, T = 10, B = 24;
  const pts = d.points.filter((p) => p[key] != null).map((p) => ({ t: p.t, v: p[key] }));
  if (!pts.length || W < 80) return;
  const f = key === "disk" ? d.forecast : null;
  const end = d.to + (f ? Math.min(f.days, range * .3) * DAY : 0);
  const X = (t) => L + (Math.max(t, d.from) - d.from) / (end - d.from) * (W - L - R);
  const Y = (v) => T + (100 - Math.min(100, v)) / 100 * (H - T - B);
  const n = (v) => v.toFixed(1);
  // A longer time without measurements is a gap in the line.
  const gap = range > 31 ? 4 * DAY : range > 7 ? 1.5 * DAY : DAY / 4;
  let path = "";
  pts.forEach((p, k) => { path += `${k && p.t - pts[k - 1].t <= gap ? "L" : "M"}${n(X(p.t))},${n(Y(p.v))}${pts[k + 1] && pts[k + 1].t - p.t <= gap ? "" : "h.01"}`; });
  const grid = [0, 50, 100].map((v) => `<line class="grid-line" x1="${L}" x2="${W - R}" y1="${n(Y(v))}" y2="${n(Y(v))}"/><text x="${L - 8}" y="${n(Y(v) + 4)}" text-anchor="end">${v}%</text>`).join("");
  let limit = "";
  if (key === "disk") {
    // The label is above the line, or below it where the disk is fuller.
    const y = Y(DISK_FULL), above = !pts.some((p) => X(p.t) < L + 90 && p.v > DISK_FULL - 2);
    limit = `<line class="limit" x1="${L}" x2="${W - R}" y1="${n(y)}" y2="${n(y)}"/><text class="limit-t" x="${L + 4}" y="${n(above ? y - 3 : y + 14)}">Alert at ${DISK_FULL}%</text>`;
  }
  const lastP = pts[pts.length - 1], now = d.to - lastP.t <= gap;
  let more = "";
  if (f && now) {
    const days = Math.min((end - lastP.t) / DAY, (f.limit - lastP.v) / f.slope);
    more = `<path class="fc" d="M${n(X(lastP.t))},${n(Y(lastP.v))}L${n(X(lastP.t + days * DAY))},${n(Y(lastP.v + days * f.slope))}"/>`;
  }
  const lab = (t) => dayShort(new Date(t * 1000));
  const mid = (d.from + d.to) / 2;
  el.innerHTML = `<svg width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" aria-hidden="true">${grid}${limit}
    <text x="${L}" y="${H - 5}">${lab(d.from)}</text><text x="${n(X(mid))}" y="${H - 5}" text-anchor="middle">${lab(mid)}</text><text x="${n(X(d.to))}" y="${H - 5}" text-anchor="${end > d.to + range * .05 * DAY ? "middle" : "end"}">Today</text>
    ${more}<path class="ln" d="${path}"/>${now ? `<circle class="dot" cx="${n(X(lastP.t))}" cy="${n(Y(lastP.v))}" r="4"/>` : ""}
    <g class="hv" hidden><line y1="${T}" y2="${H - B}"/><circle class="dot" r="5"/></g></svg><div class="tip" hidden></div>`;
  const when = (t) => { const x = new Date(t * 1000); return range > 31 ? dayLong(x) : `${dayLong(x)}, ${x.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}`; };
  el.hits = pts.map((p) => ({ x: X(p.t), y: Y(p.v), html: `<b>${p.v.toFixed(1)}%</b><span>${when(p.t)}</span>` }));
}

// showTip shows the value nearest to the pointer, or none for null.
function showTip(el, k) {
  const tip = $(".tip", el), hv = $(".hv", el), hit = k === null ? null : el.hits[k];
  el.hit = hit ? k : null;
  if (!tip) return;
  tip.hidden = !hit;
  el.classList.toggle("on", !!hit);
  el.querySelectorAll(".b").forEach((b, n) => b.classList.toggle("sel", n === el.hit));
  if (hv) hv.toggleAttribute("hidden", !hit);
  if (!hit) return;
  tip.innerHTML = hit.html;
  const w = tip.offsetWidth;
  tip.style.left = `${Math.max(0, Math.min(el.clientWidth - w, hit.x > el.clientWidth / 2 ? hit.x - w - 12 : hit.x + 12))}px`;
  if (hv) {
    $("line", hv).setAttribute("x1", hit.x); $("line", hv).setAttribute("x2", hit.x);
    $("circle", hv).setAttribute("cx", hit.x); $("circle", hv).setAttribute("cy", hit.y);
  }
}
const plotAt = (e) => e.target.closest ? e.target.closest(".plot") : null;
document.addEventListener("pointermove", (e) => {
  const el = plotAt(e);
  document.querySelectorAll(".plot.on").forEach((p) => { if (p !== el && p !== document.activeElement) showTip(p, null); });
  if (!el || !el.hits) return;
  const x = e.clientX - el.getBoundingClientRect().left;
  let best = 0;
  el.hits.forEach((h, k) => { if (Math.abs(h.x - x) < Math.abs(el.hits[best].x - x)) best = k; });
  showTip(el, best);
});
document.addEventListener("focusout", (e) => { const el = plotAt(e); if (el && el.hits) showTip(el, null); });
document.addEventListener("keydown", (e) => {
  const el = plotAt(e);
  if (!el || !el.hits) return;
  const top = el.hits.length - 1, cur = el.hit == null ? top + 1 : el.hit;
  const to = { ArrowLeft: Math.max(0, cur - 1), ArrowRight: Math.min(top, cur + 1), Home: 0, End: top, Escape: null }[e.key];
  if (to === undefined) return;
  e.preventDefault();
  showTip(el, to);
});
let resizeTimer = null;
window.addEventListener("resize", () => { clearTimeout(resizeTimer); resizeTimer = setTimeout(drawTrends, 100); });

function kvCard(title, rows, foot) {
  const body = rows.filter((r) => r && r[1] !== "" && r[1] != null).map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("");
  return `<section class="card"><h2>${title}</h2>${body ? `<div class="kv">${body}</div>` : `<div class="empty">No data yet.</div>`}${foot || ""}</section>`;
}

function systemCard(i) {
  const st = i.status;
  if (!st) return kvCard("System", []);
  const h = st.host;
  const old = i.mode !== "direct" && !st.entities;
  return kvCard("System", [
    ["Home Assistant", esc(st.version)],
    ["Installation", esc(st.install_type)],
    ["Operating system", st.os_version ? `Home Assistant OS ${esc(st.os_version)}` : h && h.os ? esc(h.os) : ""],
    ["Supervisor", esc(st.supervisor_version || "")],
    ["Machine", esc(st.machine || "")],
    ["Host name", esc((h && h.hostname) || i.hostname || "")],
    ["Location", esc(st.location_name || "")],
    ["Time zone", esc(st.time_zone || "")],
    ["Integrations", st.integrations ? String(st.integrations) : ""],
    ["Entities", st.entities ? String(st.entities) : ""],
  ], old && !isCustomer() ? `<div class="card-actions"><span class="muted">Update the HassFleet Connector on this home to see more details.</span></div>` : "");
}

function connectionCard(i) {
  const st = i.status || {};
  const link = (u) => (u && /^https?:\/\//i.test(u) ? `<a ${outLink(i, u)} class="mono">${esc(u)}</a>${linkOdd(u) ? `<br><span class="small warn-text">${esc(linkOdd(u))}</span>` : ""}` : "");
  return kvCard("Connection", [
    ["Type", esc(MODE_LABEL[i.mode] || i.mode)],
    ["Connector", esc(i.connector_version || "")],
    ["Switched off there", isCustomer() ? "" : (i.denied || []).map((d) => ({ restart: "Restart", install: "Installing updates", notify: "Notifications", backup: "Backups" })[d]).filter(Boolean).join(", ")],
    ["Connected", i.online && i.since ? esc(ago(i.since)) : i.online ? "Yes" : `<span class="err-text">No</span>${i.last_ok ? ` · last seen ${esc(ago(i.last_ok))}` : ""}`],
    ["Connects from", esc((i.remote || "").replace(/:\d+$/, ""))],
    ["URL", link(i.url)],
    ["Address you set", link(i.open_url)],
    ["External URL", link(st.external_url)],
    ["Home Assistant Cloud", link(st.remote_url)],
    ["Internal URL", link(st.internal_url)],
    ["Local network", link(st.local_url)],
    ["Home Assistant user", !st.user ? "" : !st.not_admin ? `${esc(st.user)} · administrator` :
      `${esc(st.user)} · <span class="err-text">not an administrator</span>, so ${brandHtml()} cannot read the repairs and logs. ${
      i.mode === "direct" ? `Make this user an administrator in Home Assistant (Settings › People)${can(i, "manage") ? `, or <a href="#" data-a="token" data-id="${esc(i.id)}">replace the token</a>` : ""}.`
      : "Make this user an administrator in Home Assistant (Settings › People), or put an administrator's long-lived token in <span class=\"mono\">HA_TOKEN</span> and restart the connector."}`],
    ["Last checked", st.checked_at ? esc(ago(st.checked_at)) : "Never"],
    ["Problem", i.last_error ? `<span class="err-text">${esc(i.last_error)}</span>` : ""],
    ["Note", st.warnings && st.warnings.length ? esc(st.warnings.join(" ")) : ""],
  ], can(i, "manage") ? `<div class="card-actions"><span></span><div class="right with-menu">
      ${i.mode !== "direct" ? `<button class="btn outlined" data-a="rekey" data-id="${esc(i.id)}">New connection key</button>` : `<button class="btn outlined" data-a="token" data-id="${esc(i.id)}">Address and token</button>`}
      <button class="icon-btn ring" data-a="connection-menu" data-id="${esc(i.id)}" aria-label="More for the connection" aria-haspopup="menu">${ic("dots")}</button></div></div>` : "");
}

function instanceActivityCard(i) {
  // By ID only: the name may have been another instance's before.
  const list = S.events.filter((e) => e.instance_id === i.id).slice(0, 15);
  return `<section class="card"><h2>History</h2>${list.length ? list.map((e) => `
    <div class="li short"><span class="avatar-ic ${e.level === "info" ? "blue" : "red"}">${ic(e.level === "info" ? "history" : "alert")}</span>
      <div class="txt"><div>${esc(e.text)}</div><div class="t2">${esc(stamp(e.at))}${e.user ? ` · ${esc(e.user)}` : ""}</div></div></div>`).join("") : `<div class="empty">${noEvents("Nothing yet.")}</div>`}
    <div class="card-actions"><span></span><div class="right"><a class="btn plain" href="#/activity">All activity</a></div></div></section>`;
}

// ---- other pages ------------------------------------------------------------------------

const pageHead = (title, lead, actions = "", above = "") => `<div class="phead"><div>${above}<h1>${title}</h1>${lead ? `<p class="lead">${lead}</p>` : ""}</div>${actions ? `<div class="actions">${actions}</div>` : ""}</div>`;
const checkAllBtn = () => custHomes().some((i) => can(i, "update")) ? `<button class="btn outlined" data-a="check-all">${ic("refresh", "s")}Check all now</button>` : "";
// ofCustomers says whose a list of homes is, when it is more than one's.
function ofCustomers(list) {
  const n = new Set(list.filter((i) => groupName(i.group)).map((i) => i.group)).size;
  return !isCustomer() && n > 1 ? ` of ${n} customers` : "";
}

// noHomes stands in for a page that has nothing to list because there is nothing.
const noHomes = (title) => `<div class="page narrow">${pageHead(title, "")}<div class="card"><h2>No homes yet</h2>
  <div class="card-content"><p class="muted">${canAdd() ? "Add a Home Assistant and it shows up here." : isCustomer() ? "Your IT team adds them." : "No Home Assistant has been shared with you yet."}</p></div>
  ${canAdd() ? `<div class="card-actions"><span></span><div class="right"><button class="btn filled" data-a="add">${ic("plus", "xs")}Add a home</button></div></div>` : ""}</div></div>`;

// homeCards shows one card per home, folded to a line each when there are many.
function homeCards(list, key, card, summary) {
  const q = filterText(key);
  const shown = list.filter((i) => matches(i, q));
  if (!shown.length) return noMatch(q);
  if (list.length <= 2) return shown.map((i) => card(i, true)).join("");
  return shown.map((i) => `<div class="card foldcard"><details class="fold" data-key="${key}:${esc(i.id)}" ${S.open.has(`${key}:${i.id}`) ? "open" : ""}>
      <summary>${house(homeState(i), 36)}<span class="txt">${esc(i.name)}<span>${esc([custName(i), summary(i)].filter(Boolean).join(" · "))}</span>${key === "updates" ? workBar(i) + outcomeLine(i) : ""}</span><span class="chev">${ic("chevron")}</span></summary>
      ${card(i, false)}</details></div>`).join("");
}

function updatesPage() {
  if (!S.instances.length) return noHomes("Updates");
  const homes = custHomes();
  // A home stays for a moment after its last update went in.
  const listed = byState(homes.filter((i) => updatesOf(i).length || installing(i) || i.outcome && i.outcome.kind === "update")).map((x) => x.i);
  const withUpdates = listed.filter((i) => updatesOf(i).length);
  const rest = homes.length - withUpdates.length;
  const lead = !homes.length ? "No homes yet." : !withUpdates.length ? "Everything is up to date." :
    `${plural(withUpdates.length, "home")}${ofCustomers(withUpdates)} ${withUpdates.length === 1 ? "has" : "have"} updates.${rest ? ` ${rest === 1 ? "One is" : `${rest} are`} up to date or not known.` : ""}`;
  return `<div class="page narrow">${pageHead("Updates", lead, checkAllBtn())}
    ${custSwitch((list) => list.filter((i) => updatesOf(i).length).length)}
    ${warningBanner(homes)}
    ${listed.length > 5 ? filterBox("updates", "Search homes with updates") : ""}
    ${listed.length ? homeCards(listed, "updates", (i, title) => updatesCard(i, title), (i) => updatesOf(i).length ? plural(updatesOf(i).length, "update") : "up to date")
      : !homes.length ? "" : `<div class="card"><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">Everything is up to date</div><div class="t2">Across ${plural(homes.length, "home")}</div></div></div></div>`}</div>`;
}

function repairsPage() {
  if (!S.instances.length) return noHomes("Repairs");
  const withIssues = byState(custHomes().filter((i) => i.status && problems(i))).map((x) => x.i);
  return `<div class="page narrow">${pageHead("Repairs", withIssues.length ? `${plural(withIssues.length, "home")}${ofCustomers(withIssues)} ${withIssues.length === 1 ? "has" : "have"} something to fix.` : "Nothing needs fixing right now.", checkAllBtn())}
    ${custSwitch((list) => list.filter((i) => i.status && problems(i)).length)}
    ${withIssues.length > 5 ? filterBox("repairs", "Search homes with repairs") : ""}
    ${withIssues.length ? homeCards(withIssues, "repairs", (i, title) => repairsCard(i, title), (i) => plural(problems(i), "repair"))
      : `<div class="card"><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No repairs</div></div></div></div>`}</div>`;
}

// eventCust is whose a line is, for staff: the customer at that time.
const eventCust = (e) => isCustomer() ? "" : groupName(e.customer);

function eventRow(e, named) {
  const by = [stamp(e.at), e.user, !isCustomer() && e.ip].filter(Boolean).map(esc).join(" · ");
  const about = [named && e.instance, named && eventCust(e)].filter(Boolean).map((x) => `<b>${esc(x)}</b> · `).join("");
  return `<div class="li short"><span class="avatar-ic ${e.level === "info" ? "blue" : "red"}">${ic(e.level === "info" ? "history" : "alert")}</span>
    <div class="txt"><div>${about}${esc(e.text)}</div><div class="t2">${by}</div></div></div>`;
}

function activityPage() {
  const q = filterText("activity"), one = custOn();
  const theirs = S.events.filter((e) => !one || (one === "none" ? e.instance_id && !e.customer : e.customer === one));
  const list = theirs.filter((e) => !q || [e.instance, eventCust(e), e.text, e.user].join(" ").toLowerCase().includes(q));
  const max = S.showAll.activity ? list.length : 100;
  const title = isCustomer() ? "History" : "Activity";
  return `<div class="page narrow">${pageHead(title, isCustomer() ? "What happened to your homes." : "What happened, and who did it.")}
    ${isAdmin() ? `<div><a class="btn outlined" href="/api/security-log" download>${ic("download", "xs")}Download security log</a>
      <p class="muted small" style="margin:8px 0 0">This list keeps the latest lines. The security log also has the older ones about accounts, rights, settings and keys.</p></div>` : ""}
    ${S.events.length ? custSwitch() : ""}
    ${S.events.length ? filterBox("activity", "Search by home or words") : ""}
    <div class="card">${list.length ? list.slice(0, max).map((e) => eventRow(e, true)).join("") : `<div class="empty">${q ? `Nothing matches "${esc(q)}".` : one && S.events.length ? "Nothing about this customer lately." : noEvents("Nothing has happened yet.")}</div>`}</div>
    ${list.length > max ? `<div><button class="btn outlined" data-a="show-all" data-key="activity">Show all ${list.length}</button></div>` : ""}</div>`;
}

// ---- settings ---------------------------------------------------------------------------

// Settings sections, like Home Assistant's Settings page.
const SETTINGS = [
  { id: "people", icon: "account", color: "blue", title: "People", text: "Invite people and set their rights", admin: true },
  { id: "notifications", icon: "bell", color: "orange", title: "Notifications", text: "Alerts through Home Assistant or e-mail", admin: true },
  { id: "general", icon: "cog", color: "grey", title: "General", text: "How often homes are checked, the backup warning and limits", admin: true },
  { id: "connectors", icon: "lan", color: "green", title: "Connectors", text: "The address connectors dial", admin: true },
  { id: "remote", icon: "open", color: "purple", title: "Remote access", text: "Open a home's Home Assistant through HassFleet", admin: true },
  { id: "sso", icon: "key", color: "green", title: "Single sign-on", text: "Sign in with Authentik or another provider", admin: true },
  { id: "backups", icon: "backup", color: "blue", title: "Backups", text: "Copies of backups, and HassFleet's own backup", admin: true },
  { id: "branding", icon: "star", color: "orange", title: "Branding", text: "Your name, logo, colours, sign-in page and support contact", admin: true },
  { id: "appearance", icon: "palette", color: "purple", title: "Appearance", text: "Light, dark or follow your system", customer: true },
  { id: "security", icon: "shield", color: "red", title: "Security", text: "Two-factor sign-in, passkeys, password and sessions", customer: true },
  { id: "about", icon: "info", color: "grey", title: "About", text: "Version, what's new and earlier versions" },
];
const settingsFor = () => SETTINGS.filter((x) => isCustomer() ? x.customer : !x.admin || isAdmin());

function settingsPage() {
  const s = S.settings;
  const sec = SETTINGS.find((x) => x.id === S.settingsTab);
  if (!sec) {
    const rows = settingsFor().map((x) => `
      <a class="li click setting-row" href="#/settings/${x.id}"><span class="avatar-ic tint-${x.color}">${ic(x.icon)}</span>
        <div class="txt"><div class="t1">${x.title}</div><div class="t2">${x.id === "about" ? `HassFleet ${esc(S.me.version)} · ` : ""}${namedHtml(x.text)}</div></div>
        <span class="chev">${ic("chevron", "s")}</span></a>`).join("");
    return `<div class="page narrow">${pageHead("Settings", "")}<section class="card settings-list">${rows}</section></div>`;
  }
  let body;
  if (S.settingsTab === "people") body = usersPage();
  else if (S.settingsTab === "notifications") body = notifySettings();
  else if (S.settingsTab === "sso") body = ssoSettings();
  else if (S.settingsTab === "branding") body = brandingSettings();
  else if (S.settingsTab === "appearance") body = appearanceSettings();
  else if (S.settingsTab === "security") body = securitySettings();
  else if (S.settingsTab === "about") body = aboutPage();
  else if (!s) body = `<div class="card"><div class="empty">${loading()}</div></div>`;
  else if (S.settingsTab === "general") body = generalSettings(s);
  else if (S.settingsTab === "connectors") body = connectorsSettings(s);
  else if (S.settingsTab === "remote") body = remoteSettings(s);
  else body = backupSettings(s);
  return `<div class="page narrow ${sec.id === "branding" ? "two-col" : ""}">${pageHead(sec.title, "", "", crumbs(["#/settings", "Settings"]))}${body}</div>`;
}

function appearanceSettings() {
  const t = getTheme();
  return `<section class="card"><h2>Theme</h2><div class="card-content">
      <div class="theme-choices" role="radiogroup" aria-label="Theme">${["auto", "light", "dark"].map((v) => `
        <label><input type="radio" name="theme" value="${v}" ${t === v ? "checked" : ""}>${ic(THEME_ICON[v], "s")}${THEME_LABEL[v]}</label>`).join("")}</div>
      <p class="muted small" style="margin:12px 0 0">Saved in this browser.</p>
    </div></section>`;
}

// ---- branding ----------------------------------------------------------------------------
// The draft is what the form shows: the stored branding with what was changed
// since. The server works out the colours, so the preview shows what is used.

const HEX = /^#[0-9a-f]{6}$/i;

async function loadBranding() {
  S.brandDraft = null;
  S.brandError = "";
  try {
    const b = await api("GET", "/api/settings/brand");
    S.brandColours = await api("GET", brandPreviewURL(b));
    S.brandDraft = { ...b, newLogo: "", noLogo: false };
  } catch (err) { S.brandError = err.message; }
}

const draftLogo = (d) => d.newShown || d.newLogo || (d.noLogo ? "" : d.logo);
// The standard colours of the header and of buttons, as in app.css.
const STD_HEAD = "#14567a", STD_MAIN = "#0270ad";
// The three colours that can be chosen: the field, its picker and its key.
const BRAND_COLOURS = [
  { id: "bra", pick: "brp", key: "accent", label: "Main colour", hint: "Buttons and links." },
  { id: "brh", pick: "brhp", key: "header", label: "Header colour", hint: "The header bar and the sign-in panel. Empty: it follows the main colour." },
  { id: "brm", pick: "brmp", key: "highlight", label: "Highlight colour", hint: "Badges, initials and selected marks. Empty: they follow the main colour." },
];
const brandPreviewURL = (d) => "/api/settings/brand/preview?" + BRAND_COLOURS.map((c) => `${c.key}=${encodeURIComponent(d[c.key].trim())}`).join("&");
// pickerColour is what a picker shows: the chosen colour, or the one in use.
function pickerColour(key) {
  const value = S.brandDraft[key].trim(), light = (S.brandColours && S.brandColours.light) || {};
  if (HEX.test(value)) return value.toLowerCase();
  if (key === "header") return light["--head"] || STD_HEAD;
  if (key === "highlight") return light["--mark"] || light["--primary"] || STD_MAIN;
  return STD_MAIN;
}

function brandPreview() {
  const d = S.brandDraft, colours = S.brandColours || {}, src = draftLogo(d);
  const mark = src ? `<img class="logo own" src="${esc(src)}" alt="">` : MARK;
  const name = src && !d.show_name ? "" : `<span class="brandname">${esc(d.name.trim() || "HassFleet")}</span>`;
  const mode = previewMode();
  const vars = Object.entries(colours[mode] || {}).map(([k, v]) => `${k}:${v}`).join(";");
  return `<div class="bp ${mode}" style="${esc(vars)}" aria-hidden="true">
      <div class="bp-head">${mark}${name || `<span class="brandname"></span>`}<span class="initials">${esc(initials(S.me.user.username))}</span></div>
      <div class="bp-nav"><span class="sel">Overview <b>1</b></span><span>Updates <b>3</b></span></div>
      <div class="bp-body"><span class="bp-pill">Selected</span><span class="bp-link">A link</span><span class="btn filled">Button</span></div>
      <div class="bp-panel"><b>${esc(d.headline.trim() || d.std_headline)}</b><span>${esc(d.welcome.trim() || d.std_welcome)}</span></div></div>${(colours.notes || []).map((n) => `<p class="muted small">${esc(n)}</p>`).join("")}`;
}

// previewMode is the look the preview shows: the picked one, or this page's.
function previewMode() {
  if (S.brandMode) return S.brandMode;
  const t = getTheme();
  return t === "auto" ? (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light") : t;
}

function showBrandPreview() {
  const box = $("#br-preview");
  if (box) box.innerHTML = brandPreview();
}

// brandColour asks for what the draft's colours lead to, once typing stops.
let brandTimer = 0;
function brandColour() {
  clearTimeout(brandTimer);
  const d = S.brandDraft;
  if (BRAND_COLOURS.some((c) => d[c.key].trim() && !HEX.test(d[c.key].trim()))) return;
  const url = brandPreviewURL(d);
  brandTimer = setTimeout(async () => {
    try {
      const colours = await api("GET", url);
      if (!S.brandDraft || brandPreviewURL(S.brandDraft) !== url) return; // typed on meanwhile
      S.brandColours = colours;
      showBrandPreview();
      for (const c of BRAND_COLOURS) { const pick = $(`#${c.pick}`); if (pick && !S.brandDraft[c.key].trim()) pick.value = pickerColour(c.key); }
    } catch (_) { /* the preview stays as it was; Save says what is wrong */ }
  }, 150);
}

// trimmedLogo is how a chosen picture will be shown: the server leaves out its
// fully transparent margins.
async function trimmedLogo(url) {
  const img = new Image();
  img.src = url;
  await img.decode();
  const canvas = document.createElement("canvas");
  const w = canvas.width = img.width, h = canvas.height = img.height;
  const g = canvas.getContext("2d");
  g.drawImage(img, 0, 0);
  const px = g.getImageData(0, 0, w, h).data;
  let left = w, top = h, right = -1, bottom = -1;
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      if (!px[(y * w + x) * 4 + 3]) continue;
      left = Math.min(left, x); right = Math.max(right, x);
      top = Math.min(top, y); bottom = Math.max(bottom, y);
    }
  }
  if (right < 0 || (!left && !top && right === w - 1 && bottom === h - 1)) return url;
  const part = g.getImageData(left, top, right - left + 1, bottom - top + 1);
  canvas.width = part.width;
  canvas.height = part.height;
  g.putImageData(part, 0, 0);
  return canvas.toDataURL("image/png");
}

// readLogo gives the chosen picture as a data: address. A large one is made
// smaller here first: the server writes it anew as a PNG with a size limit,
// which a JPEG or a big picture often exceeds. The server checks it either way.
async function readLogo(file) {
  if (!["image/png", "image/jpeg"].includes(file.type)) throw new Error("The logo must be a PNG or JPEG picture");
  if (file.size > 10 << 20) throw new Error("This file is too big for a logo");
  let pic;
  try { pic = await createImageBitmap(file); } catch (_) { throw new Error("This picture could not be read"); }
  const side = Math.max(pic.width, pic.height), thin = Math.min(pic.width, pic.height);
  if (thin < 32) throw new Error("The logo must be at least 32 pixels wide and high");
  if (file.type === "image/png" && side <= 1024 && file.size <= 100 << 10) {
    return await new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(r.result);
      r.onerror = () => reject(new Error("This picture could not be read"));
      r.readAsDataURL(file);
    });
  }
  const canvas = document.createElement("canvas");
  for (let want = 600; ; want *= 0.75) {
    // Never so small that the short side drops under 32 pixels.
    const scale = Math.min(1, 1024 / side, Math.max(want / side, 32 / thin));
    canvas.width = Math.round(pic.width * scale);
    canvas.height = Math.round(pic.height * scale);
    canvas.getContext("2d").drawImage(pic, 0, 0, canvas.width, canvas.height);
    const url = canvas.toDataURL("image/png");
    // About 270 KB of picture, under what the server keeps.
    if (url.length <= 360000 || want <= 128) return url;
  }
}

function brandingSettings() {
  if (!isAdmin()) return "";
  const d = S.brandDraft;
  if (!d) return `<div class="card"><div class="empty">${S.brandError ? esc(S.brandError) : loading()}</div></div>`;
  const src = draftLogo(d);
  const field = (id, label, value, extra, hint = "") => `<div class="field"><label for="${id}">${label}</label><input id="${id}" value="${esc(value)}" autocomplete="off" data-bwignore spellcheck="false" ${extra}>${hint ? `<span class="hint">${hint}</span>` : ""}</div>`;
  const colour = (c) => `<div class="field"><label for="${c.id}">${c.label}</label>
        <div class="colour-row"><input type="color" id="${c.pick}" aria-label="Pick the ${c.label.toLowerCase()}" value="${esc(pickerColour(c.key))}">
          <input id="${c.id}" value="${esc(d[c.key])}" maxlength="7" placeholder="Standard" autocomplete="off" data-bwignore spellcheck="false">
          <button class="btn outlined" type="button" data-br="std-colour" data-key="${c.key}" aria-label="Standard ${c.label.toLowerCase()}">Standard</button></div>
        <span class="hint">${c.hint}</span></div>`;
  const part = (title, body) => `<section class="card"><h2>${title}</h2><div class="card-content">${body}</div></section>`;
  const logoRow = `<div class="field"><label for="brl">Logo</label>
        <div class="br-logo"><span class="br-thumb">${src ? `<img class="logo own" src="${esc(src)}" alt="The chosen logo">` : MARK}</span>
          <span class="txt"><b>${src ? "Your logo" : "No logo of your own"}</b><span>PNG or JPEG, at least 32 pixels wide and high. It is also the icon of the browser tab.</span></span>
          <span class="br-btns"><button class="btn outlined" type="button" data-br="pick-logo" aria-label="${src ? "Replace the logo" : "Choose a logo"}">${src ? "Replace" : "Choose"}</button>
            ${src ? `<button class="btn plain" type="button" data-br="no-logo" aria-label="Remove the logo">Remove</button>` : ""}</span>
          <input id="brl" type="file" accept="image/png,image/jpeg" hidden></div></div>`;
  return `<div class="br-grid">
    <aside class="br-side"><section class="card"><div class="h2row"><h2>Preview</h2><div class="seg" role="group" aria-label="Preview in">
      ${["light", "dark"].map((m) => `<button type="button" data-br="mode" data-mode="${m}" aria-pressed="${previewMode() === m}">${THEME_LABEL[m]}</button>`).join("")}</div></div>
      <div class="card-content" id="br-preview">${brandPreview()}</div></section></aside>
    <form id="br-form" novalidate>
      ${part("Name and logo", `${field("brn", "Name", d.name, `maxlength="40" placeholder="HassFleet"`, "Shown when signing in, in the header, in e-mails and in authenticator apps. Empty means HassFleet.")}
        ${logoRow}
        ${src ? `<label class="check"><input type="checkbox" id="brs" ${d.show_name ? "checked" : ""}>Show the name beside the logo</label>` : ""}`)}
      ${part("Colours", `${BRAND_COLOURS.map(colour).join("")}
        <p class="muted small">Written as # and six letters or digits. Status colours (green, amber, red, and the blue for updates) never change.</p>`)}
      ${part("Sign-in page", `<p class="muted small">Anyone who can reach ${brandHtml()} sees these.</p>
        ${field("brhl", "Headline", d.headline, `maxlength="60" placeholder="${esc(d.std_headline)}"`)}
        ${field("brwl", "Welcome line", d.welcome, `maxlength="160" placeholder="${esc(d.std_welcome)}"`, "Empty means the standard words.")}`)}
      ${part("Support contact", `<p class="muted small">Customers see this under <b>Need a hand?</b> Leave it empty to show none.</p>
        ${field("brsn", "Support name", d.support_name, `maxlength="60"`)}
        <div class="br-two">${field("brsp", "Phone number", d.support_phone, `maxlength="40" type="tel"`)}
        ${field("brse", "E-mail address", d.support_email, `maxlength="100" type="email"`)}</div>
        <div class="switch-row"><button class="switch" type="button" role="switch" aria-checked="${d.signin_support}" aria-label="Show support contact on the sign-in page" data-br="signin-support"></button><span>Show support contact on the sign-in page</span></div>`)}
      <div class="br-savebar"><div class="card br-save"><p class="form-error" id="br-err" role="alert" hidden></p>
        <div class="card-actions"><span></span><div class="right"><button class="btn plain" type="button" data-br="reset">Reset to default</button><button class="btn filled" type="submit">Save</button></div></div></div></div></form></div>`;
}

// brandSaved shows the new branding right away, on this page too.
async function brandSaved(text) {
  await loadMe();
  await loadBranding();
  renderShell();
  toast(text);
}

document.addEventListener("input", (e) => {
  const t = e.target, d = S.brandDraft;
  if (!d || !t.closest("#br-form")) return;
  const colour = BRAND_COLOURS.find((c) => t.id === c.id || t.id === c.pick);
  if (colour) {
    d[colour.key] = t.value;
    if (t.id === colour.pick) $(`#${colour.id}`).value = t.value;
    else if (HEX.test(t.value.trim())) $(`#${colour.pick}`).value = t.value.trim().toLowerCase();
    return brandColour();
  }
  const key = { brn: "name", brhl: "headline", brwl: "welcome", brsn: "support_name", brsp: "support_phone", brse: "support_email" }[t.id];
  if (!key) return;
  d[key] = t.value;
  if (["name", "headline", "welcome"].includes(key)) showBrandPreview();
});

document.addEventListener("change", async (e) => {
  const t = e.target, d = S.brandDraft;
  if (!d || !t.closest("#br-form")) return;
  if (t.id === "brs") { d.show_name = t.checked; showBrandPreview(); }
  if (t.id !== "brl" || !t.files[0]) return;
  try {
    const url = await readLogo(t.files[0]);
    d.newShown = await trimmedLogo(url);
    d.newLogo = url;
    d.noLogo = false;
    renderPage();
  } catch (err) { t.value = ""; const box = $("#br-err"); box.textContent = err.message; box.hidden = false; toast(err.message); }
});

document.addEventListener("click", async (e) => {
  const b = e.target.closest("[data-br]"), d = S.brandDraft;
  if (!b || !d) return;
  if (b.dataset.br === "pick-logo") $("#brl").click();
  if (b.dataset.br === "no-logo") { d.newLogo = d.newShown = ""; d.noLogo = true; renderPage(); $("[data-br=pick-logo]").focus(); }
  if (b.dataset.br === "mode") {
    S.brandMode = b.dataset.mode;
    for (const x of b.parentElement.children) x.setAttribute("aria-pressed", String(x === b));
    showBrandPreview();
  }
  if (b.dataset.br === "std-colour") {
    const c = BRAND_COLOURS.find((x) => x.key === b.dataset.key);
    d[c.key] = "";
    $(`#${c.id}`).value = "";
    $(`#${c.pick}`).value = pickerColour(c.key);
    brandColour();
  }
  if (b.dataset.br === "signin-support") { d.signin_support = !d.signin_support; b.setAttribute("aria-checked", String(d.signin_support)); }
  if (b.dataset.br === "reset") {
    if (!(await confirmDialog("Go back to the standard look?", "The name, logo, colours, words on the sign-in page and support contact are removed. Authenticator apps and passkeys set up before keep the name they have.", "Reset", true))) return;
    try {
      await api("DELETE", "/api/settings/brand");
      await brandSaved("Branding reset");
    } catch (err) { toast(err.message); }
  }
});

document.addEventListener("submit", async (e) => {
  if (e.target.id !== "br-form") return;
  e.preventDefault();
  const d = S.brandDraft;
  if (!d) return;
  try {
    await api("PUT", "/api/settings/brand", {
      name: d.name, accent: d.accent.trim(), header: d.header.trim(), highlight: d.highlight.trim(), show_name: d.show_name,
      headline: d.headline, welcome: d.welcome, signin_support: d.signin_support,
      support_name: d.support_name, support_phone: d.support_phone, support_email: d.support_email,
      logo: d.newLogo ? d.newLogo.slice(d.newLogo.indexOf(",") + 1) : undefined, remove_logo: d.noLogo,
    });
    await brandSaved("Branding saved");
  } catch (err) {
    const box = $("#br-err");
    if (!box) return toast(err.message);
    box.textContent = err.message; box.hidden = false; box.scrollIntoView({ block: "nearest" });
  }
});

// openChecklist is what it takes to open homes through HassFleet, and how far
// this HassFleet is with it.
function openChecklist(s) {
  const d = (s.open_domain || EXAMPLE_DOMAIN).replace(/:\d+$/, "");
  const homes = S.instances.filter((i) => i.mode !== "direct");
  const allowed = homes.filter((i) => i.open && i.open.allowed).length, on = homes.filter((i) => i.open && i.open.on).length;
  const steps = [
    [!!s.open_domain, "Domain for homes", s.open_domain ? `Set to <span class="mono">${esc(s.open_domain)}</span>.` : "Enter it above."],
    [false, "Wildcard DNS", `A DNS record for <span class="mono">*.${esc(d)}</span> that points at your reverse proxy.`],
    [false, "Wildcard certificate", `A certificate for <span class="mono">*.${esc(d)}</span> in the reverse proxy.`],
    [false, "Proxy rule", `The proxy (for example Zoraxy) sends <span class="mono">*.${esc(d)}</span> to the address of this dashboard, with WebSockets and no limit on the size of uploads (backups are large).`],
    [allowed > 0, "Connector permission", `Turn on <b>Allow opening from HassFleet</b> in the connector of each home. ${allowed} of ${plural(homes.length, "home")} with a connector allow it.`],
    [on > 0, "Switch", `Switch it on from each home's page. ${on} switched on. For a customer's own people, also tick <b>Let their people open their homes</b> on the customer's page.`],
  ];
  return `<ul class="check-list">${steps.map(([done, t, text], n) => `<li><span class="mark ${done ? "done" : ""}">${done ? ic("check", "xs") : n + 1}</span><span><b>${t}</b><br><span class="small muted">${text}</span></span></li>`).join("")}</ul>
    ${s.open_domain ? `<p class="muted small" style="margin:0">Test opens an address under the domain and shows whether DNS, certificate and proxy lead here.</p>` : ""}`;
}

function generalSettings(s) {
  if (!isAdmin()) return "";
  return `<form class="card" id="gen-form"><h2>Checks and limits</h2><div class="card-content">
      <div class="field"><label for="ps">Check every (seconds)</label><input id="ps" autocomplete="off" data-bwignore type="number" min="30" max="3600" value="${esc(s.poll_seconds)}"></div>
      <div class="field"><label for="bd">Warn when the last backup is older than (days)</label><input id="bd" autocomplete="off" data-bwignore type="number" min="1" max="90" value="${esc(s.backup_days)}"></div>
      <div class="field"><label for="hpc">Homes staff can add per customer</label><input id="hpc" autocomplete="off" data-bwignore type="number" required min="0" max="10000" value="${esc(s.limits.homes_per_customer)}"><span class="hint">Admins are not held to this.</span></div>
      <div class="field"><label for="dpc">Of those, direct connections</label><input id="dpc" autocomplete="off" data-bwignore type="number" required min="0" max="10000" value="${esc(s.limits.direct_per_customer)}"><span class="hint">0 means only admins add direct connections or change their address.</span></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>`;
}

function connectorsSettings(s) {
  if (!isAdmin()) return "";
  return `<form class="card" id="set-form"><h2>Connectors</h2><div class="card-content">
      <div class="field"><label for="pa">Domain or IP address for connectors</label><input id="pa" autocomplete="off" data-bwignore value="${esc(s.public_address)}"><span class="hint">Where connectors dial in: https:// for your web proxy, or name:port for the connector port. Used in new connection keys.</span></div>
      <p class="muted small">Certificate fingerprint: <span class="mono">${esc(s.fingerprint)}</span></p>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>`;
}

// EXAMPLE_DOMAIN is a domain of its own, not a name below the dashboard's.
const EXAMPLE_DOMAIN = "example-homes.net";

function remoteSettings(s) {
  if (!isAdmin()) return "";
  return `<form class="card" id="od-form"><h2>Open Home Assistant</h2><div class="card-content">
      <p class="muted" style="margin-top:0">People can open a home's Home Assistant from ${brandHtml()}, also when that home cannot be reached from outside. Every home gets its own address, such as <span class="mono">julian.${esc(s.open_domain || EXAMPLE_DOMAIN)}</span>.</p>
      ${s.open_domain_shares ? `<p class="warn-text">This domain is on the same site as ${esc(s.open_domain_shares)}, where the dashboard is. A home's pages can set cookies for it. It keeps working, but move to a separate domain, used for nothing else, when you can.</p>` : ""}
      <div class="field"><label for="od">Domain for homes</label><input id="od" autocomplete="off" data-bwignore value="${esc(s.open_domain || "")}" placeholder="${EXAMPLE_DOMAIN}" autocapitalize="off" spellcheck="false"><span class="hint">Use a separate domain, used for nothing else, not a name under the domain of this dashboard. Empty means nobody can open a home through ${brandHtml()}.</span></div>
      <label class="check nk"><input type="checkbox" id="od-tidy" ${s.open_tidy_cookies ? "checked" : ""}><span><span class="t1">Remove cookies set for the whole domain</span><span class="t2">One home's pages can set a cookie that the browser then sends to every home. ${brandHtml()} tells the browser to forget those for the domain above. Leave this off if a sign-in service in front of it keeps its cookie on that domain. A domain used for nothing else is safest.</span></span></label>
      ${openChecklist(s)}
    </div><div class="card-actions"><span></span><div class="right">${s.open_test ? `<a class="btn plain" href="${esc(s.open_test)}" target="_blank" rel="noopener noreferrer">Test</a>` : ""}<button class="btn filled" type="submit">Save</button></div></div></form>`;
}

function backupSettings(s) {
  if (!isAdmin()) return "";
  const on = S.instances.filter((i) => i.copy_backups);
  const used = s.disk_total ? Math.round(((s.disk_total - s.disk_free) / s.disk_total) * 100) : null;
  return `<form class="card" id="bk-form"><h2>Backups in ${brandHtml()}</h2><div class="card-content">
      <div class="field"><label for="kc">Copies to keep per home</label><input id="kc" autocomplete="off" data-bwignore type="number" min="1" max="50" value="${esc(s.keep_copies || 3)}"><span class="hint">When there are more, the oldest copy is removed, or first one that a newer copy of the same day replaces; the newest automatic copy is always kept. Lowering it removes copies right away.</span></div>
      <div class="field"><label for="cgh">Most space for the copies of one home (GB)</label><input id="cgh" autocomplete="off" data-bwignore type="number" required min="1" max="1000000" value="${esc(s.limits.copy_gb_home)}"></div>
      <div class="field"><label for="cgc">Most space for the copies of one customer (GB)</label><input id="cgc" autocomplete="off" data-bwignore type="number" required min="1" max="1000000" value="${esc(s.limits.copy_gb_customer)}"><span class="hint">A copy that would go over is not made. Copies that are there stay.</span></div>
      <label class="check"><input type="checkbox" id="eco" ${s.encrypted_copies_only ? "checked" : ""}>Only keep encrypted copies</label>
      <p class="muted small">A home whose backups have no encryption key then gets no copies.${s.copies_plain ? ` <span class="warn-text">${s.copies_plain} cop${s.copies_plain === 1 ? "y" : "ies"} here ${s.copies_plain === 1 ? "is" : "are"} not encrypted.</span>` : ""}</p>
    </div>
    <div class="kv">
      <div class="k">Stored</div><div>${s.copies ? `${s.copies} cop${s.copies === 1 ? "y" : "ies"} · ${sizeText(s.copies_size)}` : "No copies yet"}</div>
      ${used !== null ? `<div class="k">Free space</div><div>${sizeText(s.disk_free)} free on the disk of ${brandHtml()}<div class="meter ${used >= DISK_FULL ? "high" : ""}"><span style="width:${used}%"></span></div></div>` : ""}
      <div class="k">Copy automatically</div><div>${on.length ? on.slice(0, 8).map((i) => `<a href="#/instance/${encodeURIComponent(i.id)}">${esc(withCust(i))}</a>`).join(", ") + (on.length > 8 ? ` and ${on.length - 8} more` : "") : "None yet. Switch it on in the Backups card of a home."}</div>
    </div>
    <div class="card-actions"><span class="muted">A failed or damaged copy is sent as a backup notification</span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>
    <form class="card" id="sb-form"><h2>${brandHtml()}'s own backup</h2>
    <div class="li short"><span class="avatar-ic blue">${ic("shield")}</span><div class="txt"><div class="t1">Homes, people, settings and keys</div><div class="t2">Without it, every connector needs a new key when this machine breaks.</div></div></div>
    <div class="kv">
      <div class="k">Last download</div><div>${s.self_backup_at ? esc(ago(s.self_backup_at)) : `<span class="warn-text">Never</span>`}</div>
      <div class="k">Not included</div><div>Backup copies${s.copies ? ` (${sizeText(s.copies_size)})` : ""}</div>
    </div>
    <div class="card-content">
      <div class="field"><label for="sbp">Password for the backup</label><input id="sbp" type="password" autocomplete="new-password" minlength="10" maxlength="200" required><span class="hint">At least 10 characters. Without this password the backup cannot be opened.</span></div>
      <div class="field"><label for="sbp2">Repeat password</label><input id="sbp2" type="password" autocomplete="new-password" maxlength="200" required></div>
    </div>
    <div class="card-actions"><span class="muted">Restore it in the setup of a new ${brandHtml()}</span><div class="right"><button class="btn filled" type="submit">${ic("download", "xs")}Download</button></div></div></form>`;
}

// ---- single sign-on ----------------------------------------------------------------------

const ssoLabel = () => (S.me && S.me.sso && S.me.sso.label) || "single sign-on";
// SSO_ERRORS words the codes of /?sso_error=. The code itself is never shown.
const SSO_ERRORS = {
  off: () => "Single sign-on is switched off.",
  provider: () => "The sign-in provider did not answer as expected. Try again, or sign in with your password.",
  state: () => "That sign-in took too long or was already used. Try again.",
  denied: () => "Your account is not in a group that may use HassFleet. Ask your IT team.",
  name_taken: () => `A HassFleet account with your username already exists. Sign in with your password, then connect ${ssoLabel()} under Security.`,
  linked_elsewhere: () => `That ${ssoLabel()} account is already connected to another HassFleet account.`,
  no_auth_time: () => `${sentence(ssoLabel())} did not say when you signed in, so HassFleet cannot confirm it's you. Ask your IT team: an admin with a password can do this.`,
};

// goSSO leaves for the provider. It comes back to the page it left.
function goSSO(url, hash, purpose) {
  try { sessionStorage.setItem("hf-after-sso", JSON.stringify({ hash, purpose })); } catch (_) { /* ends up on the overview */ }
  location.assign(url);
}

// confirmWithSSO asks to sign in again, for a step that accounts without a
// password confirm that way. The address is HassFleet's own or nothing.
function confirmWithSSO(url) {
  if (!String(url).startsWith("/api/sso/start?")) return;
  const d = openDialog("Confirm it's you", `<p style="margin-top:0">Sign in with ${esc(ssoLabel())} once more, then do this again. It counts for 5 minutes.</p>`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Sign in with ${esc(ssoLabel())}</button>`);
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "1") return goSSO(url, location.hash, "confirm");
    closeDialog();
  });
}

// ssoResult reads what the provider's way back left behind, once.
function ssoResult() {
  const code = new URLSearchParams(location.search).get("sso_error");
  let back = null;
  try { back = JSON.parse(sessionStorage.getItem("hf-after-sso") || "null"); sessionStorage.removeItem("hf-after-sso"); } catch (_) { /* none */ }
  if (back && !String(back.hash).startsWith("#/")) back.hash = "";
  if (code !== null || back) history.replaceState(null, "", location.pathname + ((back && back.hash) || location.hash));
  const error = code === null ? "" : Object.hasOwn(SSO_ERRORS, code) ? named(SSO_ERRORS[code]()) : "Single sign-on did not work.";
  return { error, purpose: back && back.purpose };
}

async function loadSSO() {
  S.ssoDraft = null;
  S.ssoTest = null;
  S.sso = await api("GET", "/api/settings/sso").catch((err) => (S.sso && !S.sso.error ? S.sso : { error: err.message }));
}

// readSSOForm keeps what was typed, so a refresh does not lose it.
function readSSOForm() {
  const f = $("#sso-form");
  if (!f) return S.ssoDraft;
  const v = (id) => $("#" + id, f).value.trim();
  const d = { enabled: $("#so-on", f).checked, label: v("so-label"), issuer: v("so-issuer"), client_id: v("so-id"), client_secret: $("#so-secret", f).value,
    base_url: v("so-base"), admin_group: v("so-admin"), groups_claim: v("so-claim") };
  if ($("#so-scopes", f)) d.extra_scopes = v("so-scopes");
  return (S.ssoDraft = d);
}

const callbackURL = (base) => base ? base.replace(/\/+$/, "") + "/api/sso/callback" : "";

function ssoSettings() {
  if (!isAdmin()) return "";
  const s = S.sso;
  if (!s) return `<div class="card"><div class="empty">${loading()}</div></div>`;
  if (s.error) return `<div class="card"><div class="empty">${esc(s.error)}</div></div>`;
  const d = S.ssoDraft || { ...s, base_url: s.base_url || location.origin, client_secret: "" };
  const cb = callbackURL(d.base_url) || s.callback_url || "";
  const t = S.ssoTest;
  const field = (id, label, value, hint, extra = "") => `<div class="field"><label for="${id}">${label}</label><input id="${id}" value="${esc(value || "")}" spellcheck="false" autocomplete="off" data-bwignore autocapitalize="off" ${extra}>${hint ? `<span class="hint">${hint}</span>` : ""}</div>`;
  const scopes = s.extra_scopes === undefined ? "" : field("so-scopes", "Extra scopes", Array.isArray(d.extra_scopes) ? d.extra_scopes.join(" ") : d.extra_scopes, "openid, profile and email are always asked for.");
  const withGroup = S.groups.filter((g) => g.sso_group);
  return `<form class="card" id="sso-form" autocomplete="off" novalidate><h2>Provider</h2><div class="card-content">
      <label class="check"><input type="checkbox" id="so-on" ${d.enabled ? "checked" : ""}>Let people sign in with this provider</label>
      <p class="muted small" style="margin:0 0 16px">Signing in with a ${brandHtml()} password keeps working, so you can always get in when the provider is down.</p>
      ${field("so-base", `Address of ${brandHtml()}`, d.base_url, `The address people open ${brandHtml()} at.`, `type="url" placeholder="https://hassfleet.example.com"`)}
      <div class="field"><label for="so-cb">Callback URL (redirect URI)</label><div class="copybox" style="margin:0"><span class="mono" id="so-cb">${esc(cb)}</span><button type="button" class="icon-btn" data-a="copy-callback" aria-label="Copy the callback URL">${ic("copy", "s")}</button></div><span class="hint">Enter exactly this at the provider.</span></div>
      ${field("so-label", "Name on the sign-in button", d.label, "", `maxlength="60" placeholder="Authentik"`)}
      ${field("so-issuer", "Issuer address", d.issuer, "In Authentik: the provider's OpenID Configuration Issuer.", `type="url" placeholder="https://auth.example.com/application/o/hassfleet/"`)}
      <div class="row2">
        <div class="grow">${field("so-id", "Client ID", d.client_id, "")}</div>
        <div class="grow"><div class="field"><label for="so-secret">Client secret</label><input id="so-secret" type="password" autocomplete="new-password" value="${esc(d.client_secret || "")}" placeholder="${s.has_secret ? "Saved; type to replace" : ""}"><span class="hint">Stored encrypted.</span></div></div>
      </div>
      <div class="row2">
        <div class="grow">${field("so-admin", "Admin group", d.admin_group, `Members become admins of ${brandHtml()}.`)}</div>
        <div class="grow">${field("so-claim", "Groups claim", d.groups_claim, "Where the provider lists a person's groups.", `placeholder="groups"`)}</div>
      </div>
      ${scopes}
      ${t ? `<p class="${t.ok ? "form-ok" : "form-error"}" role="status">${t.ok ? "The provider answered. Signing in can work." : esc(t.problem || "The provider could not be reached.")}</p>` : ""}
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-a="sso-test">Test</button><button class="btn filled" type="submit">Save</button></div></div></form>
    <section class="card"><h2>Who gets in</h2><div class="card-content">
      <p class="muted" style="margin-top:0">People in the admin group become admins. People in a customer's group become that customer's people. Anyone else is turned away.</p>
      ${withGroup.length ? `<ul class="check-list">${withGroup.map((g) => `<li><span><a href="#/customers/${encodeURIComponent(g.id)}">${esc(g.name)}</a>: group <b>${esc(g.sso_group)}</b></span></li>`).join("")}</ul>` : `<p class="muted" style="margin:0">Set a group on a <a href="#/customers">customer's page</a>.</p>`}
    </div></section>
    <section class="card"><h2>Set up in Authentik</h2><div class="card-content">
      <ol class="steps">
        <li><div>Create a provider of the type <b>OAuth2/OpenID</b>, client type <b>Confidential</b>, with the callback URL above as redirect URI and the scopes openid, profile and email.</div></li>
        <li><div>Create an application for that provider, and give the right people access to it.</div></li>
        <li><div>Copy its issuer, client ID and client secret into the form, press Test, then Save.</div></li>
      </ol></div></section>`;
}

async function testSSO() {
  const d = readSSOForm();
  if (!d) return;
  S.ssoTest = null;
  try { S.ssoTest = await api("POST", "/api/settings/sso/test", { issuer: d.issuer }); }
  catch (err) { S.ssoTest = { ok: false, problem: err.message }; }
  renderPage();
}

async function saveSSO() {
  const d = readSSOForm();
  if (!d) return;
  const done = await stepUpDialog("Save single sign-on", `This decides who can sign in to ${brandHtml()}. Confirm it's you.`, "Save", (v) => {
    const body = { ...d, password: v.password, code: v.code };
    if (d.extra_scopes !== undefined && Array.isArray(S.sso.extra_scopes)) body.extra_scopes = d.extra_scopes.split(/[\s,]+/).filter(Boolean);
    return api("PUT", "/api/settings/sso", body);
  });
  if (!done) return;
  await loadSSO();
  await loadMe();
  toast("Single sign-on saved");
}

// downloadSelfBackup asks who it is, then saves the encrypted file.
async function downloadSelfBackup(backupPassword) {
  const done = await stepUpDialog(`Download ${brandHtml()}'s own backup`, "The file holds the keys to your homes, so confirm it's you.", "Download", async (v) => {
    const res = await fetch("/api/self-backup", {
      method: "POST", credentials: "same-origin", headers: { "X-HassFleet": "1", "Content-Type": "application/json" },
      body: JSON.stringify({ backup_password: backupPassword, password: v.password, code: v.code }),
    }).catch(() => { throw unreachable(); });
    if (!res.ok) {
      const out = (await res.json().catch(() => null)) || {};
      if (res.status === 403 && out.sso_confirm) confirmWithSSO(out.sso_confirm);
      throw new Error(sentence(out.error || `Request failed (${res.status})`));
    }
    return { disposition: res.headers.get("Content-Disposition") || "", file: await res.blob() };
  });
  if (!done) return false;
  const name = (/filename="([^"]+)"/.exec(done.out.disposition) || [])[1] || "hassfleet.hfbackup";
  const a = document.createElement("a");
  a.href = URL.createObjectURL(done.out.file);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  return true;
}

// ---- notifications ------------------------------------------------------------------

const NOTIFY_KINDS = [
  ["offline", "A home is offline", "After the minutes below, and again when it is back."],
  ["integration", "An integration fails to set up", "For example a cloud integration that cannot reach its service; and when it works again."],
  ["update_result", "An update is done or did not work", "What was updated, and what was not."],
  ["updates", "New updates are available", "Once per new version."],
  ["backup", "Backups", "The last backup is older than the backup warning under General, or a backup or copy failed; and when a new one is made."],
  ["health", "A disk fills up or a battery runs low", "When a disk is 90% full or a battery drops to 20% or lower."],
  ["security", "Sign-in problems and account changes", "Failed sign-ins, new passkeys, password, people and rights."],
];

const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

function weeklyCard(n) {
  const w = n.weekly, saved = (S.notify || {}).weekly || {};
  if (!w) return "";
  const channel = n.ha_enabled || n.mail_enabled;
  const opts = (list, cur) => list.map(([v, l]) => `<option value="${v}" ${v === cur ? "selected" : ""}>${l}</option>`).join("");
  const next = saved.on && saved.next && channel ? new Date(saved.next) : null;
  const zone = w.zone || Intl.DateTimeFormat().resolvedOptions().timeZone;
  const zones = Intl.supportedValuesOf ? [...Intl.supportedValuesOf("timeZone")] : [];
  if (!zones.includes(zone)) zones.unshift(zone);
  return `<section class="card"><h2>Weekly summary</h2><div class="card-content">
      <label class="check nk"><input type="checkbox" id="nwk" ${w.on ? "checked" : ""}><span><span class="t1">Send a summary every week</span></span></label>
      <div class="nt-fields ${w.on ? "" : "off"}"><div class="row2">
        <div class="field grow"><label for="nwd">Day</label><select id="nwd" class="select">${opts([1, 2, 3, 4, 5, 6, 0].map((d) => [d, WEEKDAYS[d]]), w.day)}</select></div>
        <div class="field grow"><label for="nwh">Time</label><select id="nwh" class="select">${opts([...Array(24).keys()].map((h) => [h, `${String(h).padStart(2, "0")}:00`]), w.hour)}</select></div>
      </div>
      <div class="field"><label for="nwz">Time zone</label><select id="nwz" class="select">${opts(zones.map((z) => [esc(z), esc(z)]), esc(zone))}</select>
        <span class="hint">Also used for the days in the history.</span></div>
      <div class="field"><label for="nwu">Address of ${brandHtml()} in e-mails</label><input id="nwu" autocomplete="off" data-bwignore value="${esc(w.url || location.origin)}" autocapitalize="off" spellcheck="false"><span class="hint">Where the button in the summary leads.</span></div></div>
      <p class="muted" style="margin:0">By e-mail you get the full table. Through Home Assistant you get a short version with only what needs you. Homes are listed per customer; customers do not get it.</p>
      ${w.on && !channel ? `<p class="warn-text" style="margin:8px 0 0">Switch on Home Assistant or e-mail above, or it goes nowhere.</p>` : ""}
    </div><div class="card-actions"><span class="muted">${next ? `Next one ${WEEKDAYS[next.getDay()]} ${dayShort(next)}, ${next.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}` : ""}</span><div class="right"><button class="btn plain" type="button" data-nt="weekly" ${channel ? "" : "disabled"}>Send now</button></div></div></section>`;
}

async function sendWeekly() {
  try {
    if (!(await saveNotify(true))) return;
    toast("Sending the summary…");
    await api("POST", "/api/notify/weekly");
    toast("Summary sent");
  } catch (err) { toast(err.message); }
  S.notify = await api("GET", "/api/notify").catch(() => S.notify);
  renderPage();
}

async function loadNotify() {
  S.notify = await api("GET", "/api/notify").catch(() => S.notify);
  S.notifyDraft = null;
  const n = S.notify;
  if (n && n.ha_instance && !(S.notifyServices || {})[n.ha_instance]) loadNotifyServices(n.ha_instance, false);
}

async function loadNotifyServices(id, rerender = true) {
  S.notifyServices = S.notifyServices || {};
  S.notifyServices[id] = { loading: true };
  if (rerender) renderPage();
  try { S.notifyServices[id] = { list: await api("GET", "/api/notify/services?instance=" + encodeURIComponent(id)) }; }
  catch (err) { S.notifyServices[id] = { error: err.message }; }
  if (route() === "settings" && S.settingsTab === "notifications") renderPage();
}

// readNotifyForm keeps what was typed, so a refresh does not lose it.
function readNotifyForm() {
  const f = $("#nt-form");
  if (!f) return S.notifyDraft || S.notify;
  const v = (id) => $("#" + id, f).value.trim();
  const kinds = {};
  NOTIFY_KINDS.forEach(([k]) => { kinds[k] = $("#nk-" + k, f).checked; });
  return {
    kinds, offline_minutes: +v("nom") || 5,
    ha_enabled: $("#nha", f).checked, ha_instance: v("nhi"), ha_service: v("nhs"),
    mail_enabled: $("#nml", f).checked, mail_host: v("nmh"), mail_port: +v("nmp") || 587, mail_security: v("nms"),
    mail_user: v("nmu"), mail_password: $("#nmw", f).value, has_password: (S.notify || {}).has_password,
    mail_from: v("nmf"), mail_to: v("nmt").split(/[,;\s]+/).filter(Boolean),
    last_error: (S.notify || {}).last_error, last_sent: (S.notify || {}).last_sent,
    mail_plain_ok: $("#nmok", f) ? $("#nmok", f).checked : undefined,
    weekly: $("#nwk", f) ? { on: $("#nwk", f).checked, day: +v("nwd"), hour: +v("nwh"), zone: v("nwz"), url: v("nwu") } : undefined,
  };
}

// Older messages said instance where HassFleet now says home.
const homeWords = (s) => sentence(named(String(s || "").replace(/\binstance\b/g, "home")));
// said is an error the form shows already.
function channelState(n, ch, said = "") {
  const err = (n.last_error || {})[ch], sent = (n.last_sent || {})[ch];
  if (err) return homeWords(err).toLowerCase() === homeWords(said).toLowerCase() ? "" : `<p class="err-text" style="margin:8px 0 0;font-size:14px">Last try failed: ${esc(homeWords(err))}</p>`;
  if (sent) return `<p class="muted" style="margin:8px 0 0;font-size:14px">Last sent ${esc(whenText(sent))}.</p>`;
  return "";
}

function notifySettings() {
  if (!isAdmin()) return "";
  const n = S.notifyDraft || S.notify;
  if (!n) return `<div class="card"><div class="empty">${loading()}</div></div>`;
  const svc = (S.notifyServices || {})[n.ha_instance] || {};
  // The team's notifications never go to a customer's home.
  const chosen = (S.instances || []).find((i) => i.id === n.ha_instance);
  const theirs = chosen && chosen.group ? chosen : null;
  const insts = (S.instances || []).filter((i) => !i.group || i === theirs).sort(byName);
  let svcField;
  if (!n.ha_instance) svcField = `<select id="nhs" class="select" disabled><option value="">Choose a home first</option></select>`;
  // Not disabled while it loads: Tab from the home would lose the keyboard.
  else if (svc.loading) svcField = `<select id="nhs" class="select"><option value="${esc(n.ha_service)}">Loading…</option></select>`;
  else if (svc.error) svcField = `<select id="nhs" class="select"><option value="${esc(n.ha_service)}">${esc(n.ha_service || "—")}</option></select><span class="hint err-text">${esc(svc.error)}</span>`;
  else {
    const list = svc.list || [];
    const opts = list.includes(n.ha_service) || !n.ha_service ? list : [n.ha_service, ...list];
    svcField = `<select id="nhs" class="select"><option value="">Choose…</option>${opts.map((s) => `<option value="${esc(s)}" ${s === n.ha_service ? "selected" : ""}>notify.${esc(s)}</option>`).join("")}</select>
      <span class="hint">mobile_app_… sends to a phone with the Companion app. persistent_notification shows it in Home Assistant itself.</span>`;
  }
  const chk = (id, on, label, hint = "") => `<label class="check nk"><input type="checkbox" id="${id}" ${on ? "checked" : ""}><span><span class="t1">${label}</span>${hint ? `<span class="t2">${hint}</span>` : ""}</span></label>`;
  // Sending without encryption to another machine is asked for by name. What
  // was saved like that before is ticked already.
  const plain = n.mail_security === "none" && !["", "localhost", "::1"].includes(n.mail_host) && !n.mail_host.startsWith("127.");
  const stored = (S.notify || {}).mail_security === "none" && (S.notify || {}).mail_host === n.mail_host;
  return `<form id="nt-form" autocomplete="off">
    <section class="card"><h2>Notify me when</h2><div class="card-content">
      ${NOTIFY_KINDS.map(([k, l, h]) => chk("nk-" + k, n.kinds[k], l, h)).join("")}
      <div class="field" style="margin-top:12px"><label for="nom">Offline for at least (minutes)</label><input id="nom" autocomplete="off" data-bwignore type="number" min="1" max="1440" value="${esc(n.offline_minutes)}"><span class="hint">Short drops, such as a connector restarting for an update, are not sent.</span></div>
      <p class="muted small" style="margin:0">Alerts that follow each other within 20 seconds are sent as one message.</p>
      <p class="muted small" style="margin:8px 0 0">A customer's alert addresses, set on their page, get offline and backup alerts about their own homes. That needs e-mail below.</p>
    </div></section>

    <section class="card"><h2>Home Assistant</h2><div class="card-content">
      ${chk("nha", n.ha_enabled, "Send through Home Assistant", "Uses a notify service on one of your homes, for example your phone's Companion app.")}
      <div class="nt-fields ${n.ha_enabled ? "" : "off"}">
        <div class="field"><label for="nhi">Home</label><select id="nhi" class="select"><option value="">Choose…</option>${insts.map((i) => `<option value="${esc(i.id)}" ${i.id === n.ha_instance ? "selected" : ""}>${esc(i.name)}${i === theirs ? " (a customer's home)" : ""}</option>`).join("")}</select>
          <span class="hint">Pick a home of no customer that is online most of the time. Needs connector 0.5.0 or later.</span>
          ${theirs ? `<span class="hint err-text">${esc(theirs.name)} belongs to ${esc(groupName(theirs.group) || "a customer")}, so nothing is sent there. Choose a home without a customer.</span>` : ""}</div>
        <div class="field"><label for="nhs">Notify service</label>${svcField}</div>
        ${channelState(n, "ha", svc.error)}
      </div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-nt="test-ha" ${n.ha_enabled ? "" : "disabled"}>Send test</button></div></div></section>

    <section class="card"><h2>E-mail</h2><div class="card-content">
      ${chk("nml", n.mail_enabled, "Send by e-mail", "Through your own mail server (SMTP).")}
      <div class="nt-fields ${n.mail_enabled ? "" : "off"}">
        <div class="row2">
          <div class="field grow"><label for="nmh">Mail server</label><input id="nmh" autocomplete="off" data-bwignore value="${esc(n.mail_host)}" placeholder="smtp.example.com"></div>
          <div class="field port"><label for="nmp">Port</label><input id="nmp" autocomplete="off" data-bwignore type="number" min="1" max="65535" value="${esc(n.mail_port)}"></div>
        </div>
        <div class="field"><label for="nms">Encryption</label><select id="nms" class="select">
          ${[["starttls", "STARTTLS (usually port 587)"], ["tls", "TLS (usually port 465)"], ["none", "None (no encryption)"]].map(([v, l]) => `<option value="${v}" ${v === n.mail_security ? "selected" : ""}>${l}</option>`).join("")}</select></div>
        ${plain ? `<label class="check nk"><input type="checkbox" id="nmok" ${n.mail_plain_ok ?? stored ? "checked" : ""}><span><span class="t1">Send without encryption to this server anyway</span><span class="t2 warn-text">Alerts name homes and their addresses. Others on the way to the server can read them.</span></span></label>` : ""}
        <div class="row2">
          <div class="field grow"><label for="nmu">Username</label><input id="nmu" value="${esc(n.mail_user)}" autocomplete="off"><span class="hint">Leave empty if the server needs no sign-in.</span></div>
          <div class="field grow"><label for="nmw">Password</label><input id="nmw" type="password" value="${esc(n.mail_password || "")}" autocomplete="new-password" placeholder="${n.has_password ? "Saved; type to replace" : ""}"><span class="hint">Stored encrypted.</span></div>
        </div>
        <div class="field"><label for="nmf">From</label><input id="nmf" autocomplete="off" data-bwignore value="${esc(n.mail_from)}" placeholder="${brandHtml()} &lt;fleet@example.com&gt;"></div>
        <div class="field"><label for="nmt">To</label><input id="nmt" autocomplete="off" data-bwignore value="${esc((n.mail_to || []).join(", "))}" placeholder="you@example.com"><span class="hint">Separate more addresses with commas.</span></div>
        ${channelState(n, "mail")}
      </div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-nt="test-mail" ${n.mail_enabled ? "" : "disabled"}>Send test</button></div></div></section>

    ${weeklyCard(n)}

    <div class="form-end"><button class="btn filled" type="submit">Save</button></div>
  </form>`;
}

async function saveNotify(quiet = false) {
  const v = readNotifyForm();
  const body = { ...v };
  delete body.has_password; delete body.last_error; delete body.last_sent; delete body.weekly;
  if (!(await asked("Save notifications", "Save", () => api("PUT", "/api/notify", body), "This changes where messages go. Confirm it's you."))) return false;
  if (v.weekly) await api("PUT", "/api/notify/weekly", v.weekly);
  await loadNotify();
  if (!quiet) toast("Notifications saved");
  return true;
}

async function testNotify(ch) {
  try {
    if (!(await saveNotify(true))) return;
    toast("Sending a test…");
    await api("POST", "/api/notify/test", { channel: ch });
    toast(ch === "ha" ? "Test sent through Home Assistant" : "Test e-mail sent");
  } catch (err) { toast(err.message); }
  S.notify = await api("GET", "/api/notify").catch(() => S.notify);
  renderPage();
}

function securitySettings() {
  const sec = S.security;
  return `${securityCard()}
    ${isAdmin() ? httpsCard() : ""}
    ${ssoCard()}
    ${sec && !hasPassword() ? "" : `<form class="card" id="pw-form"><h2>Password</h2><div class="card-content">
      <input type="text" autocomplete="username" value="${esc(S.me.user.username)}" hidden>
      <div class="field"><label for="pc">Current password</label><input id="pc" type="password" autocomplete="current-password"></div>
      <div class="field"><label for="pk">Code from your authenticator app</label><input id="pk" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>
      <div class="field"><label for="pn">New password</label><input id="pn" type="password" autocomplete="new-password"><span class="hint">At least 10 characters. Other sessions are logged out${sec && sec.sso && sec.sso.linked ? ` and ${esc(ssoLabel())} is disconnected` : ""}.</span></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Change password</button></div></div></form>`}`;
}

// httpsCard: whether the dashboard refuses to work without HTTPS.
function httpsCard() {
  const s = S.settings;
  if (!s) return "";
  const on = !!s.require_https;
  const fixed = s.require_https_env ? "Set by HASSFLEET_REQUIRE_HTTPS on the server." : !on && !s.secure ? "Open the dashboard at its https:// address to switch this on." : "";
  return `<section class="card"><h2>Require HTTPS</h2><div class="card-content">
      <p class="muted" style="margin:0">${on ? "On. The dashboard only works over HTTPS." : "Off. The dashboard also works over plain HTTP."} Connectors are not affected, and localhost always works.</p></div>
    <div class="card-actions"><span class="muted">${fixed}</span><div class="right">
      <button class="btn outlined" data-sec="https" data-on="${on}" ${s.require_https_env || (!on && !s.secure) ? "disabled" : ""}>${on ? "Switch off" : "Switch on"}</button></div></div></section>`;
}

// hasPassword: false for accounts that sign in through single sign-on only.
const hasPassword = () => !(S.security && S.security.sso && S.security.sso.has_password === false);

function ssoCard() {
  const x = S.security && S.security.sso;
  if (!x || !(x.available || x.linked || !hasPassword())) return "";
  const label = esc(x.label || ssoLabel());
  const text = !hasPassword() ? "Your account is managed there, with its own password and second step."
    : x.linked ? "You can sign in with it instead of your password." : "Sign in with it instead of your password. Your rights here stay as they are.";
  const button = !hasPassword() ? "" : x.linked ? `<button class="btn outlined" data-sec="sso-unlink">Disconnect ${label}</button>`
    : x.available ? `<button class="btn filled" data-sec="sso-link">Connect ${label}</button>` : "";
  return `<section class="card"><h2>Single sign-on</h2>
    <div class="li short"><span class="avatar-ic ${x.linked || !hasPassword() ? "blue" : ""}">${ic("key")}</span><div class="txt"><div class="t1">${!hasPassword() ? `You sign in with ${label}` : x.linked ? `Connected to ${label}` : `Not connected to ${label}`}</div><div class="t2">${text}</div></div></div>
    ${button ? `<div class="card-actions"><span></span><div class="right">${button}</div></div>` : ""}</section>`;
}

// ---- what's new and about --------------------------------------------------------------

const REPO = "https://github.com/TheTractorHacker/HassFleet";
const vparts = (v) => String(v).split(".").map((n) => parseInt(n, 10) || 0);
function vcmp(a, b) {
  const x = vparts(a), y = vparts(b);
  for (let i = 0; i < 3; i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) - (y[i] || 0);
  return 0;
}
const known = (v) => RELEASES.some((r) => r.version === v);

function releaseBars(list, running, openFirst) {
  return list.map((r, n) => `<details class="release" ${openFirst && n === 0 ? "open" : keptOpen(`release:${r.version}`)}>
    <summary><span class="rel-v">v${esc(r.version)}</span>${r.version === running ? `<span class="tag">Running</span>` : ""}
      <span class="rel-n">${r.notes.length} change${r.notes.length === 1 ? "" : "s"}</span>${ic("chevron", "s rel-chev")}</summary>
    <ul>${r.notes.map((t) => `<li>${esc(t)}</li>`).join("")}</ul></details>`).join("");
}

// showWhatsNew opens the notes of versions this browser has not seen yet.
// A browser that never saw any gets only the running version's notes.
function showWhatsNew(all = false) {
  const running = S.me && S.me.version;
  if (!running || !known(running) || $("#dialog") || isCustomer()) return;
  const seen = localStorage.getItem("hf-seen-version");
  let list;
  if (all) list = RELEASES.slice(0, 6);
  else if (!seen) list = RELEASES.filter((r) => r.version === running);
  else list = RELEASES.filter((r) => vcmp(r.version, seen) > 0 && vcmp(r.version, running) <= 0);
  if (!list.length) return;
  const d = openDialog(`What's new in ${esc(list[0].version)}?`, `<div class="releases">${releaseBars(list, running, true)}</div>`,
    `<a class="btn plain" href="${REPO}/releases" target="_blank" rel="noopener">${ic("open", "xs")}All releases</a><button class="btn filled" data-x="ok">Close</button>`);
  d.el.querySelector(".dialog").classList.add("wide-dialog");
  const done = () => { localStorage.setItem("hf-seen-version", running); closeDialog(); };
  d.actions.querySelector("[data-x=ok]").onclick = done;
  d.el.querySelector("[data-close]").onclick = done;
}

function aboutPage() {
  const v = S.me.version;
  return `<section class="card"><div class="about-head">${MARK}
      <div><div class="t1">HassFleet</div><div class="muted">Look after many Home Assistants from one place</div></div>
      <span class="tag big">${esc(v)}</span></div>
      <div class="card-content muted small">HassFleet is open source under the MIT licence. Copyright (c) 2026 Mirano. Copyright (c) 2026 TheTractorHacker.</div>
      <div class="card-actions"><span></span><div class="right">
        <button class="btn outlined" data-a="whats-new">${ic("star", "xs")}What's new</button>
        <a class="btn plain" href="${REPO}${known(v) ? `/releases/tag/v${encodeURIComponent(v)}` : "/releases"}" target="_blank" rel="noopener">${ic("open", "xs")}Release notes</a>
        <a class="btn plain" href="${REPO}/issues" target="_blank" rel="noopener">${ic("open", "xs")}Report a problem</a>
      </div></div></section>
    <section class="card"><h2>Versions</h2><div class="card-content releases">${releaseBars(RELEASES, v, false)}</div></section>`;
}

async function loadSettings() {
  S.settings = isCustomer() ? null : await api("GET", "/api/settings").catch(() => S.settings);
  S.security = await api("GET", "/api/security").catch(() => S.security);
}

function securityCard() {
  const sec = S.security;
  if (!sec) return `<section class="card"><div class="empty">${loading()}</div></section>`;
  const pk = sec.passkeys || [];
  const others = `${sec.sessions > 1 ? `<button class="btn plain" data-sec="others">Log out other sessions</button>` : ""}<button class="btn plain" data-sec="everywhere">Sign out everywhere</button>`;
  if (!hasPassword()) return `<section class="card"><h2>Sessions</h2><div class="card-actions"><span class="muted">${sec.sessions} active session${sec.sessions === 1 ? "" : "s"}</span><div class="right">${others}</div></div></section>`;
  return `<section class="card"><h2>Two-step sign-in</h2>
    <div class="li short"><span class="avatar-ic blue">${ic("shield")}</span><div class="txt"><div class="t1">Two-factor sign-in is on</div>
      <div class="t2">${sec.recovery_left} of 10 recovery codes left${sec.recovery_left < 3 ? ` · <span class="err-text">make new ones</span>` : ""}</div></div></div>
    <div class="li short"><span class="avatar-ic">${ic("key")}</span><div class="txt"><div class="t1">Passkeys</div>
      <div class="t2">${passkeysAvailable() ? "Sign in with your fingerprint, face or device PIN. A passkey replaces password and code." : `Passkeys need HTTPS. Open ${brandHtml()} through its HTTPS address (for example via your reverse proxy) to add one.`}</div></div></div>
    ${pk.map((p) => `<div class="li short sub"><div class="txt"><div class="t1">${esc(p.name)}</div><div class="t2">${esc(p.rp_id)} · added ${esc(dateText(p.created, true))}${p.last_used ? ` · last used ${esc(whenText(p.last_used))}` : " · never used"}</div></div>
      <button class="btn danger" data-sec="pk-del" data-id="${esc(p.id)}" data-name="${esc(p.name)}">Remove</button></div>`).join("")}
    <div class="card-actions"><span class="muted">${sec.sessions} active session${sec.sessions === 1 ? "" : "s"}</span><div class="right">
      ${others}
      <button class="btn plain" data-sec="recovery">New recovery codes</button>
      <button class="btn plain" data-sec="totp">Replace authenticator</button>
      ${passkeysAvailable() ? `<button class="btn filled" data-sec="pk-add">${ic("plus", "xs")}Add passkey</button>` : ""}
    </div></div></section>`;
}

// stepUpDialog asks for the password and a code again before a sensitive
// change, and makes the change from inside the dialog: a typo shows there, and
// nothing typed before is lost. run gets {password, code, name}. Resolves to
// {out}, what run gave, or to null when it was cancelled. An account without a
// password has nothing to type here. When it has to sign in again at the
// provider, nothing is asked: the server's refusal brings up confirmWithSSO.
// Once confirmed, it is only asked to go on.
async function stepUpDialog(title, text, okLabel, run, extra = "") {
  // Whether it is confirmed changes with time, so ask again for those.
  if (!S.security || !hasPassword()) S.security = await api("GET", "/api/security").catch(() => S.security);
  const pw = hasPassword();
  if (!pw && !extra && !(S.security.sso && S.security.sso.confirmed)) return { out: await run({ password: "", code: "", name: "" }) };
  return new Promise((resolve) => {
    let busy = false;
    const d = openDialog(title, `<p class="muted" style="margin-top:0">${text}</p>
      <form id="su-form" novalidate>${extra}
        ${pw ? `<div class="field"><label for="sup">Password</label><input id="sup" type="password" autocomplete="current-password"></div>
        <div class="field"><label for="suc">Code from your authenticator app</label><input id="suc" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>` : ""}
        <p class="form-error" id="su-error" role="alert" hidden></p>
        <button type="submit" hidden></button>
      </form>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">${okLabel}</button>`,
      () => { if (!busy) resolve(null); });
    (extra ? $("#suname") : pw ? $("#sup") : d.actions.querySelector("[data-x=ok]")).focus();
    const button = d.actions.querySelector("[data-x=ok]");
    const ok = async () => {
      if (busy) return;
      const v = { password: pw ? $("#sup").value : "", code: pw ? $("#suc").value.trim() : "", name: $("#suname") ? $("#suname").value.trim() : "" };
      const error = d.body.querySelector("#su-error");
      error.hidden = true;
      busy = true; button.disabled = true;
      try {
        resolve({ out: await run(v) });
        if (d.el.isConnected) closeDialog();
      } catch (err) {
        busy = false; button.disabled = false;
        // Gone: cancelled meanwhile, or the provider's question took its place.
        if (!d.el.isConnected) { resolve(null); toast(err.message); return; }
        error.textContent = err.message;
        error.hidden = false;
        if (pw) { $("#suc").value = ""; $("#sup").select(); }
      }
    };
    d.actions.querySelector("[data-x=cancel]").onclick = closeDialog;
    button.onclick = ok;
    $("#su-form").onsubmit = (e) => { e.preventDefault(); ok(); };
  });
}

// confirmItsYou gets this session confirmed, which downloading a backup copy
// and removing a home ask for. Resolves to true once it is; it then counts for
// a few minutes. An account without a password signs in at the provider again
// and then does the step once more.
async function confirmItsYou(title, text, okLabel) {
  S.security = await api("GET", "/api/security");
  if (S.security.unlocked) return true;
  if (!hasPassword()) {
    await api("POST", "/api/security/confirm", {}).catch((err) => { toast(err.message); });
    return false;
  }
  const passkey = passkeysAvailable() && (S.security.passkeys || []).some((p) => p.rp_id === location.hostname);
  return new Promise((resolve) => {
    const d = openDialog(title, `<p class="muted" style="margin-top:0">${text}</p>
      <form id="cf-form" novalidate>
        <div class="field"><label for="cfp">Password</label><input id="cfp" type="password" autocomplete="current-password"></div>
        <div class="field"><label for="cfc">Code from your authenticator app</label><input id="cfc" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>
        <p class="form-error" id="cf-error" hidden></p>
        <button type="submit" hidden></button>
      </form>`,
      `<button class="btn plain" data-x="cancel">Cancel</button>${passkey ? `<button class="btn plain" data-x="passkey">${ic("key", "xs")}Use a passkey</button>` : ""}<button class="btn filled" data-x="ok">${okLabel}</button>`,
      () => resolve(false));
    const done = (v) => { resolve(v); if (d.el.isConnected) closeDialog(); };
    const fail = (err) => {
      const at = d.body.querySelector("#cf-error");
      at.textContent = err.name === "NotAllowedError" ? "Cancelled" : err.message;
      at.hidden = false;
    };
    const ok = async () => {
      try {
        await api("POST", "/api/security/confirm", { password: $("#cfp").value, code: $("#cfc").value.trim() });
        done(true);
      } catch (err) { fail(err); }
    };
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(false);
    d.actions.querySelector("[data-x=ok]").onclick = ok;
    if (passkey) d.actions.querySelector("[data-x=passkey]").onclick = async () => {
      try {
        const begin = await api("POST", "/api/security/confirm/passkey/begin");
        const cred = await navigator.credentials.get({ publicKey: requestOptions(begin.publicKey) });
        await api("POST", "/api/security/confirm/passkey/finish", assertionJSON(cred));
        done(true);
      } catch (err) { fail(err); }
    };
    d.body.querySelector("#cf-form").onsubmit = (e) => { e.preventDefault(); ok(); };
    $("#cfp").focus();
  });
}

// asked makes a change, and when the server wants to know it's really you,
// asks for that and makes it once more. Resolves to {out}, or null when it was
// cancelled.
async function asked(title, okLabel, run, text = "This changes who can do or see what. Confirm it's you.") {
  try {
    return { out: await run() };
  } catch (err) {
    if (!err.confirm) throw err;
    if (!(await confirmItsYou(title, text, okLabel))) return null;
    return { out: await run() };
  }
}

async function downloadCopy(inst, copy) {
  try {
    if (!(await confirmItsYou("Download this copy", `A backup copy holds everything of ${esc(inst.name)}, including passwords. Confirm it's you.`, "Download"))) return;
  } catch (err) { toast(err.message); return; }
  const a = document.createElement("a");
  a.href = `/api/instances/${encodeURIComponent(inst.id)}/copies/${encodeURIComponent(copy)}`;
  a.download = "";
  a.click();
}

function showCodesDialog(title, text, codes) {
  const d = openDialog(title, `<p class="muted" style="margin-top:0">${text}</p>${recoveryBlock(codes)}`,
    `<span></span><button class="btn filled" data-x="done">Done</button>`);
  wireRecovery(d.el, codes);
  d.actions.querySelector("[data-x=done]").onclick = closeDialog;
}

// scanDialog shows the new authenticator's QR code and takes its first code.
// Resolves to the new recovery codes, or null when it was closed.
function scanDialog(t) {
  return new Promise((resolve) => {
    const d = openDialog("Scan the new QR code", `<form id="rtc-form" novalidate><div class="qr"><img src="${esc(t.qr)}" alt="QR code" width="180" height="180"></div>
      <p class="muted" style="font-size:14px">Key: <span class="mono">${esc(t.secret.replace(/(.{4})/g, "$1 ").trim())}</span></p>
      <div class="field"><label for="rtc">Code from the new app</label><input id="rtc" inputmode="numeric" autocomplete="one-time-code" maxlength="6"></div>
      <p class="form-error" id="rtc-error" role="alert" hidden></p></form>`,
      `<button class="btn plain" type="button" data-x="cancel">Cancel</button><button class="btn filled" type="submit" form="rtc-form">Verify</button>`, () => resolve(null));
    $("#rtc").focus();
    d.actions.querySelector("[data-x=cancel]").onclick = closeDialog;
    $("#rtc-form").onsubmit = async (e) => {
      e.preventDefault();
      try {
        const r = await api("POST", "/api/2fa/confirm", { code: $("#rtc").value.trim() });
        resolve(r.recovery_codes);
        if (d.el.isConnected) closeDialog();
      } catch (err) {
        const box = d.body.querySelector("#rtc-error");
        box.textContent = err.message; box.hidden = false;
        $("#rtc").select();
      }
    };
  });
}

async function securityAction(kind, el) {
  try {
    if (kind === "sso-link") {
      const done = await stepUpDialog(`Connect ${esc(ssoLabel())}`, "Who signs in there gets into this account. Confirm it's you.", "Continue",
        (v) => api("POST", "/api/sso/link", { password: v.password, code: v.code }));
      if (!done) return;
      return goSSO("/api/sso/start?purpose=link", "#/settings/security", "link");
    } else if (kind === "sso-unlink") {
      const done = await stepUpDialog(`Disconnect ${esc(ssoLabel())}?`, "You sign in with your password and authenticator app again. Your other sessions are logged out. Confirm it's you.", "Disconnect",
        (v) => api("DELETE", "/api/sso/link", { password: v.password, code: v.code }));
      if (!done) return;
      toast("Disconnected");
    } else if (kind === "others") {
      await api("POST", "/api/security/logout-others");
      toast("Other sessions logged out");
    } else if (kind === "everywhere") {
      if (!(await confirmDialog("Sign out everywhere?", "You are logged out on every device, this one too.", "Sign out"))) return;
      await api("POST", "/api/security/logout-all");
      return forgetSignIn();
    } else if (kind === "https") {
      const require = el.dataset.on !== "true";
      const done = await asked(require ? "Require HTTPS" : "Stop requiring HTTPS", require ? "Switch on" : "Switch off",
        () => api("PUT", "/api/settings/https", { require }),
        require ? "Over plain HTTP the dashboard then stops working for everyone. Confirm it's you." : "Passwords can then be sent without encryption. Confirm it's you.");
      if (!done) return;
      toast(require ? "HTTPS is now required" : "HTTPS is no longer required");
    } else if (kind === "recovery") {
      const done = await stepUpDialog("New recovery codes", "Your old recovery codes stop working.", "Make new codes", (v) => api("POST", "/api/security/recovery", v));
      if (!done) return;
      showCodesDialog("Your new recovery codes", "Each code works once. Store them somewhere safe.", done.out.recovery_codes);
    } else if (kind === "totp") {
      const done = await stepUpDialog("Replace authenticator", "You will scan a new QR code. The current app stops working once the new one is confirmed.", "Continue", (v) => api("POST", "/api/2fa/begin", v));
      if (!done) return;
      const codes = await scanDialog(done.out);
      if (codes) showCodesDialog("Your new recovery codes", "The authenticator is replaced and other sessions are logged out. Your recovery codes are new too.", codes);
    } else if (kind === "pk-add") {
      const done = await stepUpDialog("Add a passkey", "Confirm it's you, then follow your browser or phone.", "Continue",
        async (v) => ({ name: v.name, options: await api("POST", "/api/passkeys/begin", { password: v.password, code: v.code }) }),
        `<div class="field"><label for="suname">Name</label><input id="suname" autocomplete="off" data-bwignore placeholder="e.g. iPhone, YubiKey, Windows Hello" maxlength="60"></div>`);
      if (!done) return;
      const cred = await navigator.credentials.create({ publicKey: creationOptions(done.out.options.publicKey) });
      await api("POST", `/api/passkeys/finish?name=${encodeURIComponent(done.out.name || "Passkey")}`, attestationJSON(cred));
      toast("Passkey added");
    } else if (kind === "pk-del") {
      const done = await stepUpDialog(`Remove ${esc(el.dataset.name)}?`, "You can no longer sign in with this passkey.", "Remove",
        (v) => api("DELETE", `/api/passkeys/${encodeURIComponent(el.dataset.id)}`, v));
      if (!done) return;
      toast("Passkey removed");
    }
  } catch (err) {
    toast(err.name === "NotAllowedError" ? "Cancelled" : err.message);
  }
  await loadSettings();
  renderPage();
}

// ---- rights helpers ------------------------------------------------------------------

const LEVELS = ["view", "update", "manage"];
const LEVEL_LABEL = { view: "View", update: "Update", manage: "Manage" };
const LEVEL_HINT = {
  view: "See status, updates, repairs, activity and Home Assistant's errors",
  update: "Also install updates and check now",
  manage: "Also rename, connection keys, remove, and add homes to the customer",
};
// LEVEL_TEXT is what a customer's person may do, in words.
const LEVEL_TEXT = { view: "Can view only", update: "Can view and update" };
const levelRank = (l) => LEVELS.indexOf(l) + 1;
const isAdmin = () => !!(S.me && S.me.user && S.me.user.role === "admin");
const isCustomer = () => !!(S.me && S.me.user && S.me.user.role === "customer");
const can = (i, l) => levelRank(i.access) >= levelRank(l);
const groupName = (id) => (S.groups.find((g) => g.id === id) || {}).name || "";
// custName is whose a home is, for staff; "" when there are no customers.
const custName = (i) => isCustomer() || !S.groups.length ? "" : groupName(i.group) || "No customer";
const custKey = (i) => groupName(i.group) ? i.group : "none";
const withCust = (i) => [i.name, custName(i)].filter(Boolean).join(" · ");
// The customer staff choose to look at. Overview, Updates, Repairs and Activity
// then show only that one, until they choose all again.
const custOn = () => !isCustomer() && S.groups.length ? S.cust : "";
const inCust = (i) => !custOn() || custKey(i) === custOn();
const custHomes = () => S.instances.filter(inCust);
// denies: the connector's owner switched this off.
const denies = (i, what) => (i.denied || []).includes(what);
const canAdd = () => isAdmin() || S.groups.some((g) => g.access === "manage");
// customerOf is the customer and level of an account or invite.
function customerOf(x) {
  const g = (x.access || []).find((a) => a.group) || {};
  const c = x.customer;
  return { id: (c && c.id) || (typeof c === "string" && c) || g.group || "", level: x.level || g.level || "view" };
}

function accessSummary(x) {
  if (x.role === "admin") return "Admin · everything";
  const allGroups = S.allGroups || S.groups;
  const group = (id) => (allGroups.find((g) => g.id === id) || {}).name || "removed customer";
  if (x.role === "customer") { const c = customerOf(x); return `${group(c.id)} · ${LEVEL_TEXT[c.level] || ""}`; }
  if (!x.access || !x.access.length) return "No access yet";
  const instName = (id) => (S.instances.find((i) => i.id === id) || {}).name || "removed home";
  return x.access.map((g) => `${g.all ? "All customers, also new ones" : g.group ? group(g.group) : instName(g.instance)}: ${LEVEL_LABEL[g.level]}`).join(" · ");
}

// signInText says how an account gets in.
function signInText(x) {
  const parts = [];
  if (x.managed_by_sso) parts.push(`Signs in with ${esc(ssoLabel())}`);
  else {
    parts.push(x.two_factor ? "Two-factor on" : `<span class="err-text">Two-factor not set up yet</span>`);
    if (x.passkeys) parts.push(plural(x.passkeys, "passkey"));
    if (x.sso) parts.push(`${esc(ssoLabel())} connected`);
  }
  parts.push(x.last_login ? `last login ${esc(whenText(x.last_login))}` : "never logged in");
  return parts.join(" · ");
}

// ---- users page ----------------------------------------------------------------------

async function loadUsers() {
  S.users = await api("GET", "/api/users").catch(() => S.users);
  S.allGroups = S.groups;
}

function usersPage() {
  const u = S.users;
  if (!u) return `<div class="card"><div class="empty">${loading()}</div></div>`;
  const q = filterText("people");
  const found = u.users.filter((x) => !q || [x.username, accessSummary(x)].join(" ").toLowerCase().includes(q));
  const row = (x) => `
    <div class="li person"><span class="initials soft">${esc(initials(x.username))}</span>
      <div class="txt"><div class="t1">${esc(x.username)}${x.you ? `<span class="tag">You</span>` : ""}${disabledTag(x)}</div>
        <div class="t2">${esc(accessSummary(x))}</div>
        <div class="t2">${signInText(x)}</div></div>
      <div class="row-actions">
        ${x.managed_by_sso ? "" : `<button class="btn plain" data-u="edit" data-id="${esc(x.id)}">${x.role === "customer" ? "Change" : "Rights"}</button>`}
        ${x.you ? "" : `<button class="icon-btn" data-u="menu" data-id="${esc(x.id)}" aria-label="More for ${esc(x.username)}" aria-haspopup="menu">${ic("dots")}</button>`}
      </div></div>`;
  const staff = found.filter((x) => x.role !== "customer"), theirs = found.filter((x) => x.role === "customer");
  const invites = u.invites.map((iv) => `
    <div class="li person"><span class="avatar-ic">${ic("link")}</span>
      <div class="txt"><div>${iv.kind === "reset" ? `Sign-in reset for <b>${esc(iv.username)}</b>` : `New ${iv.role === "admin" ? "admin" : iv.role === "customer" ? "customer account" : "user"}`}</div>
        <div class="t2">${iv.kind === "new" ? `${esc(accessSummary(iv))} · ` : ""}made by ${esc(iv.by)} · expires ${esc(until(iv.expires))}</div></div>
      <div class="row-actions"><button class="btn plain" data-u="withdraw" data-id="${esc(iv.id)}">Withdraw</button></div></div>`).join("");
  return `${u.users.length > 8 ? filterBox("people", "Search people") : ""}
    <section class="card"><h2>Your team</h2>${staff.map(row).join("") || `<div class="empty">Nobody matches "${esc(q)}".</div>`}
      <div class="card-actions"><span class="muted">Everyone signs in with a password and an authenticator app, or through single sign-on.</span><div class="right">
        <button class="btn filled" data-u="invite">${ic("plus", "xs")}Invite person</button></div></div></section>
    ${theirs.length ? `<section class="card"><h2>Customers' people</h2>${theirs.map(row).join("")}
      <div class="card-actions"><span class="muted">They see only their own customer's homes.</span><div class="right"><a class="btn plain" href="#/customers">Customers</a></div></div></section>` : ""}
    ${invites ? `<section class="card"><h2>Open invite links</h2>${invites}</section>` : ""}`;
}

const disabledTag = (x) => x.disabled ? `<span class="tag">Disabled</span>` : "";

function until(t) {
  const h = Math.round((new Date(t) - Date.now()) / 3600000);
  return h <= 1 ? "within an hour" : `in ${h} hours`;
}

// accessDialog edits a role and rights. Resolves to {role, access}, or
// {role, customer, level} for a customer's person, or null.
function accessDialog(title, init, okLabel) {
  return new Promise((resolve) => {
    const cur = {};
    for (const g of init.access || []) cur[g.all ? "all" : g.group ? `g:${g.group}` : `i:${g.instance}`] = g.level;
    const theirs = init.role === "customer" ? customerOf(init) : { id: "", level: "view" };
    const sel = (key, name) => `<select data-k="${esc(key)}" aria-label="Level for ${esc(name)}">
      <option value="">No access</option>${LEVELS.map((l) => `<option value="${l}" ${cur[key] === l ? "selected" : ""}>${LEVEL_LABEL[l]}</option>`).join("")}</select>`;
    const groups = S.groups.map((g) => {
      const n = homesOf(g.id).length;
      return `<div class="acc-row" data-name="${esc(g.name.toLowerCase())}"><span>${ic("folder", "s")}<span><b>${esc(g.name)}</b><small>${plural(n, "home")}</small></span></span>${sel(`g:${g.id}`, g.name)}</div>`;
    }).join("");
    const insts = [...S.instances].sort((a, b) => (groupName(a.group) || "￿").localeCompare(groupName(b.group) || "￿") || byName(a, b))
      .map((i) => `<div class="acc-row" data-name="${esc(`${i.name} ${groupName(i.group)}`.toLowerCase())}"><span><span>${esc(i.name)}${i.group ? `<small>${esc(groupName(i.group))}</small>` : ""}</span></span>${sel(`i:${i.id}`, i.name)}</div>`).join("");
    const choice = (v, t1, t2) => `<label class="choice"><input type="radio" name="role" value="${v}" ${init.role === v ? "checked" : ""}><div><div class="t1">${t1}</div><div class="t2">${t2}</div></div></label>`;
    const d = openDialog(esc(title), `
      <div class="choices">
        ${choice("user", "Staff", "Only the customers and homes you choose below.")}
        ${choice("admin", "Admin", "Everything, including people, customers and settings.")}
        ${S.groups.length ? choice("customer", "Customer", "A person of one customer. They see only that customer's homes, in a simpler view.") : ""}
      </div>
      <div id="acc-cust" ${init.role === "customer" ? "" : "hidden"}>
        <div class="field"><label for="acc-c">Customer</label><select id="acc-c" class="select"><option value="">Choose a customer</option>${S.groups.map((g) => `<option value="${esc(g.id)}" ${theirs.id === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select></div>
        <p class="form-error" id="acc-err" role="alert" hidden></p>
        ${["view", "update"].map((l) => `<label class="radio"><input type="radio" name="clevel" value="${l}" ${theirs.level === l ? "checked" : ""}><span><span class="t1">${LEVEL_TEXT[l]}</span><span class="muted">${l === "view" ? "See their homes, updates and history." : "Also install updates, check now and back up."}</span></span></label>`).join("")}
      </div>
      <div id="acc-rights" ${init.role === "user" ? "" : "hidden"}>
        <dl class="legend">${LEVELS.map((l) => `<dt>${LEVEL_LABEL[l]}</dt><dd>${LEVEL_HINT[l]}</dd>`).join("")}</dl>
        <h3 class="acc-h">Customers</h3>
        <div class="acc-row" data-name="all customers"><span>${ic("folder", "s")}<span><b>All customers</b><small>Also those added later. Homes without a customer are not part of it.</small></span></span>${sel("all", "all customers")}</div>
        ${groups}
        ${insts ? `<h3 class="acc-h">Single homes</h3><p class="muted acc-note">Adds to what the home's customer gives. The highest level counts.</p>
          ${S.instances.length > 8 ? `<label class="fbox">${ic("magnify", "s")}<input type="search" data-dfilter autocomplete="off" data-bwignore placeholder="Search homes" aria-label="Search homes"></label>` : ""}${insts}` : `<p class="muted">Add homes first.</p>`}
      </div>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">${esc(okLabel)}</button>`, () => resolve(null));
    d.el.querySelector(".dialog").classList.add("wide-dialog");
    d.body.addEventListener("change", (e) => {
      if (e.target.name !== "role") return;
      $("#acc-rights").hidden = e.target.value !== "user";
      $("#acc-cust").hidden = e.target.value !== "customer";
    });
    const done = (v) => { resolve(v); closeDialog(); };
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    d.actions.querySelector("[data-x=ok]").onclick = () => {
      const role = d.body.querySelector("input[name=role]:checked").value;
      if (role === "customer") {
        const customer = $("#acc-c").value;
        if (!customer) {
          const err = $("#acc-err");
          err.textContent = "Choose the customer this person belongs to.";
          err.hidden = false;
          d.body.querySelector("#acc-c-btn")?.focus();
          return;
        }
        return done({ role, customer, level: d.body.querySelector("input[name=clevel]:checked").value });
      }
      const access = [];
      d.body.querySelectorAll("select[data-k]").forEach((s) => {
        if (!s.value) return;
        const [kind, id] = [s.dataset.k.slice(0, 1), s.dataset.k.slice(2)];
        access.push(s.dataset.k === "all" ? { all: true, level: s.value } : kind === "g" ? { group: id, level: s.value } : { instance: id, level: s.value });
      });
      done({ role, access });
    };
  });
}

function linkDialog(title, text, token) {
  const link = `${location.origin}${location.pathname}#/invite/${token}`;
  const d = openDialog(esc(title), `<p class="muted" style="margin-top:0">${text}</p>
    <div class="copybox"><span class="mono" id="inv-link">${esc(link)}</span>
      <button class="icon-btn sm" data-x="copy" aria-label="Copy link">${ic("copy", "s")}</button></div>
    <p class="muted small">Works once and expires in 48 hours. Send it through a channel you trust; anyone with the link can use it.</p>`,
    `<span></span><button class="btn filled" data-x="done">Done</button>`);
  d.body.querySelector("[data-x=copy]").onclick = () => copyText(link, $("#inv-link"));
  d.actions.querySelector("[data-x=done]").onclick = closeDialog;
}

async function userAction(kind, el) {
  const id = el.dataset.id;
  const user = S.users && S.users.users.find((x) => x.id === id);
  try {
    if (kind === "invite" || kind === "invite-cust") {
      const g = kind === "invite-cust" && S.groups.find((x) => x.id === id);
      const init = g ? { role: "customer", customer: g.id, level: g.sso_level || "view" } : { role: "user", access: [] };
      const v = await accessDialog(g ? `Invite someone of ${g.name}` : "Invite person", init, "Make invite link");
      if (!v) return;
      let r;
      if (v.role === "admin") {
        const done = await stepUpDialog("Invite an admin", "An admin can do everything. Confirm it's you.", "Make invite link", (c) => api("POST", "/api/invites", { ...v, ...c }));
        if (!done) return;
        r = done.out;
      } else {
        const done = await asked("Make invite link", "Make invite link", () => api("POST", "/api/invites", v),
          "Whoever gets this link can manage homes, so confirm it's you.");
        if (!done) return;
        r = done.out;
      }
      linkDialog("Invite link", `Send this link to the person you invite. They choose a username and password, and set up their authenticator app.`, r.token);
    } else if (kind === "edit" && user) {
      const v = await accessDialog(`Rights of ${user.username}`, user, "Save");
      if (!v) return;
      const save = (c) => api("PATCH", `/api/users/${encodeURIComponent(id)}`, { ...v, ...c });
      if (v.role === "admin" && user.role !== "admin") {
        if (!(await stepUpDialog(`Make ${esc(user.username)} an admin?`, "An admin can do everything. Confirm it's you.", "Make admin", save))) return;
      } else if (!(await asked(`Rights of ${esc(user.username)}`, "Save", () => save()))) return;
      toast("Rights saved");
    } else if (kind === "menu" && user) {
      const items = [];
      if (!user.managed_by_sso && !user.disabled) items.push({ icon: "key", label: "Reset sign-in", run: () => userAction("reset", el) });
      if (user.sessions > 0) items.push({ icon: "logout", label: "Sign out their sessions", run: () => userAction("end-sessions", el) });
      items.push(user.disabled ? { icon: "ok", label: "Enable account", run: () => userAction("enable", el) }
        : { icon: "offline", label: "Disable account", danger: true, run: () => userAction("disable", el) });
      items.push({ icon: "close", label: "Remove", danger: true, run: () => userAction("remove", el) });
      openMenu(el, items);
      return;
    } else if (kind === "reset" && user) {
      const done = await stepUpDialog(`Reset sign-in for ${esc(user.username)}?`,
        "You get a link with which they set a new password and authenticator app. They are logged out right away, and their passkeys are removed once they use the link.", "Make reset link",
        (c) => api("POST", `/api/users/${encodeURIComponent(id)}/reset`, c));
      if (!done) return;
      linkDialog("Reset link", `Send this link to ${esc(user.username)}.`, done.out.token);
    } else if (kind === "remove" && user) {
      if (!(await confirmDialog(`Remove ${user.username}?`, "They are logged out and can no longer sign in. The activity log keeps their name.", "Remove", true))) return;
      if (!(await asked(`Remove ${esc(user.username)}`, "Remove", () => api("DELETE", `/api/users/${encodeURIComponent(id)}`)))) return;
      toast("Person removed");
    } else if (kind === "end-sessions" && user) {
      if (!(await confirmDialog(`Sign ${user.username} out everywhere?`, "They are logged out on every device and can sign in again.", "Sign out"))) return;
      await api("POST", `/api/users/${encodeURIComponent(id)}/logout`);
      toast("Signed out");
    } else if ((kind === "disable" || kind === "enable") && user) {
      const off = kind === "disable";
      if (off && !(await confirmDialog(`Disable ${user.username}?`, "They are logged out and cannot sign in until you enable the account again. Their rights and sign-in details are kept. Open reset links for them are removed.", "Disable", true))) return;
      if (!(await asked(off ? `Disable ${esc(user.username)}` : `Enable ${esc(user.username)}`, off ? "Disable" : "Enable",
        () => api("PUT", `/api/users/${encodeURIComponent(id)}/disabled`, { disabled: off })))) return;
      toast(off ? "Account disabled" : "Account enabled");
    } else if (kind === "withdraw") {
      await api("DELETE", `/api/invites/${encodeURIComponent(id)}`);
      toast("Link withdrawn");
    } else if (kind === "g-add") {
      const name = await promptDialog("Add a customer", "Name", "");
      if (!name) return;
      const g = await api("POST", "/api/groups", { name });
      toast("Customer added");
      if (g && g.id) location.hash = `#/customers/${encodeURIComponent(g.id)}`;
    } else if (kind === "g-rename") {
      const g = S.groups.find((x) => x.id === id);
      const name = g && (await promptDialog("Rename customer", "Name", g.name));
      if (!name) return;
      await api("PATCH", `/api/groups/${encodeURIComponent(id)}`, { name });
    } else if (kind === "g-delete") {
      const g = S.groups.find((x) => x.id === id);
      const choice = g && (await removeCustomerDialog(g));
      if (!choice) return;
      if (!(await asked(`Remove ${esc(g.name)}`, "Remove", () => api("DELETE", `/api/groups/${encodeURIComponent(id)}`, choice)))) return;
      toast("Customer removed");
      location.hash = "#/customers";
    }
  } catch (err) {
    toast(err.message);
  }
  await loadInstances();
  await loadUsers();
  renderShell();
}

// moveDialog asks where a home goes and, when it leaves a customer, what
// becomes of what was kept of it. Resolves to the change, or null.
function moveDialog(inst) {
  return new Promise((resolve) => {
    const old = groupName(inst.group);
    const d = openDialog(`Move ${esc(inst.name)}`, `<div class="field"><label for="mg">Customer</label>
      <select id="mg" class="select"><option value="">No customer</option>${S.groups.map((g) => `<option value="${esc(g.id)}" ${inst.group === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select>
      <span class="hint">The old customer's people lose access right away, a waiting connection key stops working, open sessions end and rights given on this home itself are removed. Your team's rights on a customer count for its homes.</span></div>
      ${old ? `<div id="mh" hidden><div class="sub">History and backup copies</div>
        <label class="radio"><input type="radio" name="mh" value="keep" checked><span><span class="t1">Keep them</span><span class="muted">Only your team members with rights on ${esc(old)} see what is from before.</span></span></label>
        <label class="radio"><input type="radio" name="mh" value="delete"><span><span class="t1">Delete them</span><span class="muted">The trends and backup copies of this home are gone for good.</span></span></label></div>` : ""}`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">Move</button>`, () => resolve(null));
    const done = (v) => { resolve(v); closeDialog(); };
    d.body.addEventListener("change", () => { const h = $("#mh"); if (h) h.hidden = $("#mg").value === (inst.group || ""); });
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    d.actions.querySelector("[data-x=ok]").onclick = () => {
      const pick = d.body.querySelector("input[name=mh]:checked");
      done({ group: $("#mg").value, history: pick ? pick.value : "keep" });
    };
  });
}

// ---- invite links (not signed in) ----------------------------------------------------

async function renderInvite(token) {
  if (S.me.logged_in) {
    formScreen("inv-form", "Invite link",
      `<p class="lead">You are logged in as <b>${esc(S.me.user.username)}</b>. Log out first to use this link, or open it in a private window.</p>`,
      `<button class="btn filled" type="button" id="inv-out">Log out</button><a class="btn plain" href="#/fleet">Back to the overview</a>`);
    $("#inv-out").onclick = async () => { await api("POST", "/api/logout").catch(() => {}); await loadMe(); render(); };
    return;
  }
  let iv;
  try { iv = await api("POST", "/api/invite/check", { token }); }
  catch (err) {
    formScreen("inv-form", "Link not valid", `<p class="form-error" role="alert">${esc(err.message)}</p>`, `<a class="btn filled" href="#/">Go to login</a>`);
    return;
  }
  const reset = iv.kind === "reset";
  const draw = () => {
    formScreen("inv-form", reset ? "Set a new password" : `Join ${brandHtml()}`, `
      <p class="lead">${reset ? `For <b>${esc(iv.username)}</b>. Afterwards you set up your authenticator app again; your passkeys are removed.`
        : `${esc(iv.by)} invited you${iv.role === "admin" ? " as an <b>admin</b>" : ""}. Choose a username and password; next you set up an authenticator app.`}</p>
      <p class="form-error" id="inv-err" role="alert" hidden></p>
      ${reset ? `<input type="text" autocomplete="username" value="${esc(iv.username)}" hidden>` : `<div class="field"><label for="iu">Username</label><input id="iu" autocomplete="username" maxlength="40" required></div>`}
      <div class="field"><label for="ip">Password</label><input id="ip" type="password" autocomplete="new-password" required><span class="hint">At least 10 characters.</span></div>
      <div class="field"><label for="ip2">Repeat password</label><input id="ip2" type="password" autocomplete="new-password" required></div>`,
      `<button class="btn filled" type="submit">Continue</button><p class="signin-note">Link expires ${esc(until(iv.expires))}</p>`);
    ($("#iu") || $("#ip")).focus();
    $("#inv-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      const fail = (msg) => { const box = $("#inv-err"); box.textContent = msg; box.hidden = false; box.scrollIntoView({ block: "nearest" }); };
      if ($("#ip").value !== $("#ip2").value) return fail("The passwords do not match.");
      try {
        await api("POST", "/api/invite/accept", { token, username: reset ? "" : $("#iu").value.trim(), password: $("#ip").value });
        history.replaceState(null, "", location.pathname + "#/fleet");
        await loadMe();
        render();
      } catch (err) { fail(err.message); }
    });
  };
  draw();
}

// ---- WebAuthn: convert between JSON (base64url) and browser buffers -------------

function b64uToBuf(s) {
  const b = atob(s.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((s.length + 3) % 4));
  return Uint8Array.from(b, (c) => c.charCodeAt(0)).buffer;
}
function bufToB64u(buf) {
  return btoa(String.fromCharCode(...new Uint8Array(buf))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}
function creationOptions(o) {
  return { ...o, challenge: b64uToBuf(o.challenge), user: { ...o.user, id: b64uToBuf(o.user.id) },
    excludeCredentials: (o.excludeCredentials || []).map((c) => ({ ...c, id: b64uToBuf(c.id) })) };
}
function requestOptions(o) {
  return { ...o, challenge: b64uToBuf(o.challenge), allowCredentials: (o.allowCredentials || []).map((c) => ({ ...c, id: b64uToBuf(c.id) })) };
}
function attestationJSON(c) {
  return { id: c.id, rawId: bufToB64u(c.rawId), type: c.type, authenticatorAttachment: c.authenticatorAttachment || undefined,
    clientExtensionResults: c.getClientExtensionResults(),
    response: { clientDataJSON: bufToB64u(c.response.clientDataJSON), attestationObject: bufToB64u(c.response.attestationObject),
      transports: c.response.getTransports ? c.response.getTransports() : [] } };
}
function assertionJSON(c) {
  return { id: c.id, rawId: bufToB64u(c.rawId), type: c.type, authenticatorAttachment: c.authenticatorAttachment || undefined,
    clientExtensionResults: c.getClientExtensionResults(),
    response: { clientDataJSON: bufToB64u(c.response.clientDataJSON), authenticatorData: bufToB64u(c.response.authenticatorData),
      signature: bufToB64u(c.response.signature), userHandle: c.response.userHandle ? bufToB64u(c.response.userHandle) : null } };
}

// ---- events ------------------------------------------------------------------------------

async function refreshAll(poll = false) {
  if (!S.me || !S.me.logged_in) return; // a check that was due after logging out
  const was = S.down;
  try {
    await loadInstances(poll);
    if (wantsEvents()) await loadEvents(poll);
    if (route() === "instance" && S.instances.some((i) => i.id === S.detailId)) await loadHistory(S.detailId, poll);
    // Back again: what else the page shows is read too, unless a form was being filled in.
    if (was && !S.down && !S.notifyDraft && !S.ssoDraft && !S.brandDraft) await loadRouteData();
  } catch (_) { setDown(true); } // what was read before stays on the page
  if (!S.me || !S.me.logged_in || !S.me.setup_done || $("#dialog")) return;
  if ($(".appbar")) {
    $("#nav-main").innerHTML = navHtml();
    if (!(poll && route() === "settings" && unsaved())) renderPage();
  } else {
    renderShell();
  }
}

// unsaved: a form on the page holds something else than it was drawn with.
const unsaved = () => [...document.querySelectorAll("#page form input, #page form textarea")].some((x) =>
  x.type === "checkbox" || x.type === "radio" ? x.checked !== x.defaultChecked : x.value !== x.defaultValue);
// keptAsSaved takes what a form holds now as what it was drawn with.
function keptAsSaved(form) {
  for (const x of form.querySelectorAll("input, textarea")) { x.defaultValue = x.value; x.defaultChecked = x.checked; }
}

// jumpTo shows a part of the page below the header.
function jumpTo(id) {
  const el = document.getElementById(`sec-${id}`);
  if (el) el.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "start" });
}

function rowMenu(inst, anchor) {
  const id = inst.id, onPage = route() === "instance";
  const page = () => { location.hash = `#/instance/${encodeURIComponent(id)}`; };
  const items = [];
  if (!onPage) items.push({ icon: "info", label: "Details", run: page });
  // One way to open it, the best there is; its own address too when both work.
  if (canOpenThrough(inst)) {
    items.push({ icon: "open", label: "Open Home Assistant", run: () => openThrough(inst) });
    if (haURL(inst)) items.push({ icon: "arrow", label: "Open at its own address", hint: destOf(haURL(inst)), run: () => openHA(inst) });
  } else if (haURL(inst)) items.push({ icon: "open", label: "Open Home Assistant", hint: destOf(haURL(inst)), run: () => openHA(inst) });
  else if (can(inst, "manage")) items.push({ icon: "open", label: "Open Home Assistant…", run: () => addressDialog(inst) });
  if (problems(inst) && !onPage) items.push({ icon: "wrench", label: `Repairs (${problems(inst)})`, run: () => { S.jump = "repairs"; page(); } });
  if (canRestartNow(inst)) items.push({ icon: "restart", label: "Restart…", run: () => restartDialog([inst]) });
  if (canAcceptNow(inst)) items.push({ icon: "alert", label: "Marketplace warning…", run: () => warningDialog([inst]) });
  if (canBackupNow(inst)) items.push({ icon: "backup", label: "Back up now…", run: () => backupDialog([inst]) });
  if (can(inst, "update")) items.push({ icon: "refresh", label: "Check now", run: async () => { await api("POST", `/api/instances/${id}/refresh`).catch((err) => toast(err.message)); refreshAll(); } });
  if (can(inst, "manage")) items.push({ icon: "pencil", label: "Rename", run: async () => {
    const name = await promptDialog("Rename home", "Name", inst.name);
    if (name !== null) { await api("PATCH", `/api/instances/${id}`, { name }).catch((err) => toast(err.message)); refreshAll(); }
  } });
  if (can(inst, "manage")) items.push({ icon: "link", label: "Home Assistant address", run: () => addressDialog(inst) });
  if (inst.mode === "direct" && can(inst, "manage")) items.push({ icon: "key", label: "Address and token", run: () => tokenDialog(inst) });
  if (isAdmin() && S.groups.length) items.push({ icon: "folder", label: "Move to customer", run: async () => {
    const move = await moveDialog(inst);
    if (move === null) return;
    await asked(`Move ${esc(inst.name)}`, "Move and delete", () => api("PATCH", `/api/instances/${id}`, move),
      `What ${brandHtml()} keeps of this home is deleted and cannot be brought back. Confirm it's you.`).catch((err) => toast(err.message));
    refreshAll();
  } });
  if (inst.mode !== "direct" && can(inst, "manage")) items.push({ icon: "lan", label: "New connection key", run: () => openAddWizard(inst) });
  if (canRevoke(inst)) items.push({ icon: "key", label: "Revoke connection key", danger: true, run: () => revokeKey(inst) });
  if (can(inst, "manage")) items.push({ icon: "close", label: "Remove", danger: true, run: () => removeHome(inst) });
  openMenu(anchor, items);
}

const canRevoke = (i) => i.mode !== "direct" && can(i, "manage") && !i.revoked;

async function revokeKey(inst) {
  if (!(await confirmDialog(`Revoke the connection key of ${inst.name}?`, "Its connector is disconnected and cannot come back with the key it has. Make a new connection key to connect this home again.", "Revoke", true))) return;
  try {
    if (!(await asked(`Revoke the key of ${esc(inst.name)}`, "Revoke", () => api("POST", `/api/instances/${inst.id}/revoke`)))) return;
    toast("Connection key revoked");
  } catch (err) { toast(err.message); }
  refreshAll();
}

async function removeHome(inst) {
  const n = (inst.copies || []).length;
  const ok = await confirmDialog(`Remove ${inst.name}?`, `${brandHtml()} stops watching this home and its connector is disconnected. You can add it again later with a new key. Its trends are deleted.${n ? ` The ${n} backup cop${n === 1 ? "y" : "ies"} in ${brandHtml()} are deleted too; download them first if you want to keep them.` : ""}`, "Remove", true);
  if (!ok) return;
  const remove = () => api("DELETE", `/api/instances/${inst.id}`);
  try {
    await remove();
  } catch (err) {
    if (!err.confirm) toast(err.message);
    else {
      try {
        if (!(await confirmItsYou(`Remove ${esc(inst.name)}`, `What ${brandHtml()} keeps of this home cannot be brought back. Confirm it's you.`, "Remove"))) return;
        await remove();
      } catch (again) { toast(again.message); return; }
    }
  }
  if (route() === "instance") location.hash = "#/fleet";
  refreshAll();
}

document.addEventListener("click", (e) => {
  const u = e.target.closest("[data-u]");
  if (u && !u.closest(".popmenu")) { e.preventDefault(); e.stopPropagation(); userAction(u.dataset.u, u); return; }
  const sec = e.target.closest("[data-sec]");
  if (sec) { e.preventDefault(); securityAction(sec.dataset.sec, sec); }
});

document.addEventListener("click", (e) => {
  if (!e.target.closest(".gsearch") && !e.target.closest("[data-a=search]")) { const r = $("#gresults"); if (r) r.hidden = true; }
  if (e.target.closest("#gresults a")) {
    $("#gresults").hidden = true;
    $("#gsearch").value = "";
    $(".appbar").classList.remove("searching");
  }
});

document.addEventListener("click", async (e) => {
  const el = e.target.closest("[data-a]");
  if (!el || el.closest(".popmenu")) return;
  const a = el.dataset.a, id = el.dataset.id;
  const inst = id ? S.instances.find((i) => i.id === id) : null;
  if (a === "pick") {
    const set = S.pickedUpdates[id] || (S.pickedUpdates[id] = new Set());
    if (el.checked) set.delete(el.dataset.e); else set.add(el.dataset.e);
    return renderPage();
  }
  e.preventDefault();
  switch (a) {
    case "account": accountMenu(el); break;
    case "more-nav": openMenu(el, [
      { icon: "history", label: "Activity", run: () => { location.hash = "#/activity"; } },
      { icon: "cog", label: "Settings", run: () => { location.hash = "#/settings"; } },
    ]); break;
    case "connection-menu": if (inst) openMenu(el, [
      { icon: "link", label: "Home Assistant address", run: () => addressDialog(inst) },
      ...(canRevoke(inst) ? [{ icon: "key", label: "Revoke connection key", danger: true, run: () => revokeKey(inst) }] : []),
      { icon: "close", label: "Remove home", danger: true, run: () => removeHome(inst) },
    ]); break;
    case "search": {
      const open = $(".appbar").classList.toggle("searching");
      if (open) $("#gsearch").focus();
      else $("#gresults").hidden = true;
      break;
    }
    case "logout": logOut(); break;
    case "add": openAddWizard(); break;
    case "add-home": openAddWizard(null, el.dataset.group); break;
    case "more-homes": openMenu(el, [
      { icon: "backup", label: "Back up several homes…", run: () => backupDialog(S.instances.filter((i) => can(i, "update") && i.status && i.status.backup.available)) },
      { icon: "restart", label: "Restart several homes…", run: () => restartDialog(S.instances.filter((i) => can(i, "update"))) },
      ...(S.instances.some(canAcceptNow) ? [{ icon: "alert", label: "Accept the Marketplace warning on several homes…", run: () => warningDialog(waiting4Warning(S.instances), true) }] : []),
    ]); break;
    case "warning": if (inst) warningDialog([inst]); break;
    case "warning-many": warningDialog(waiting4Warning(custHomes()), true); break;
    case "customer-menu": openMenu(el, [
      { icon: "pencil", label: "Rename", run: () => userAction("g-rename", el) },
      { icon: "download", label: "Export data…", run: () => exportCustomer(el.dataset.id) },
      { icon: "close", label: "Remove customer", danger: true, run: () => userAction("g-delete", el) },
    ]); break;
    case "tile": S.tile = S.tile === el.dataset.tile ? "" : el.dataset.tile; renderPage(); $(`[data-tile="${el.dataset.tile}"]`)?.focus(); break;
    case "show-all": S.showAll[el.dataset.key] = true; renderPage(); break;
    case "goto": {
      const hash = `#/instance/${encodeURIComponent(id)}`;
      if (location.hash === hash) { if (el.dataset.to) jumpTo(el.dataset.to); break; }
      S.jump = el.dataset.to;
      location.hash = hash;
      break;
    }
    case "jump": jumpTo(el.dataset.to); break;
    case "address": if (inst) addressDialog(inst); break;
    case "copy-download": if (inst) downloadCopy(inst, el.dataset.copy); break;
    case "mail-add": if (addEmail()) renderPage(); $("#c-mail")?.focus(); break;
    case "mail-del": {
      const d = readCustomerForm();
      if (!d) break;
      d.alert_emails = d.alert_emails.filter((_, n) => n !== +el.dataset.n);
      renderPage();
      break;
    }
    case "copy-callback": copyText($("#so-cb").textContent, $("#so-cb")); break;
    case "sso-test": testSSO(); break;
    case "trend": {
      try { localStorage.setItem("hf-trend", el.dataset.range); } catch (_) { /* not saved */ }
      await loadHistory(S.detailId);
      renderPage();
      $(`[data-a=trend][data-range="${el.dataset.range}"]`)?.focus();
      break;
    }
    case "trend-table": S.trendTable = !S.trendTable; renderPage(); $("[data-a=trend-table]")?.focus(); break;
    case "backup-toggle": S.backupFirst = !S.backupFirst; renderPage(); break;
    case "whats-new": showWhatsNew(true); break;
    case "check-all": {
      toast(custOn() ? "Looking for new versions on the homes shown…" : "Looking for new versions on all homes…");
      const res = await Promise.all(custHomes().filter((i) => can(i, "update")).map((i) => api("POST", `/api/instances/${i.id}/refresh`).catch((err) => ({ name: i.name, check_note: err.message }))));
      // Name the homes and say why, grouped by reason.
      const why = new Map();
      for (const v of res) if (v.check_note) why.set(v.check_note, [...(why.get(v.check_note) || []), v.name]);
      toast(why.size ? "Checked. " + [...why].map(([note, names]) => `On ${andList(names)}: ${note}.`).join(" ") : "Checked. New versions can take a minute to appear.");
      refreshAll();
      setTimeout(() => refreshAll(true), 50000);
      break;
    }
    case "refresh": {
      el.disabled = true; el.textContent = "Checking…";
      try {
        const v = await api("POST", `/api/instances/${id}/refresh`);
        toast(v.check_note ? "Checked, but " + v.check_note + "." : "Checked. New versions can take a minute to appear.");
      } catch (err) { toast(err.message); }
      refreshAll();
      setTimeout(() => refreshAll(true), 50000);
      break;
    }
    case "rekey": if (inst) openAddWizard(inst); break;
    case "repair": if (inst) repairDialog(inst, el.dataset.k, +el.dataset.n); break;
    case "token": if (inst) tokenDialog(inst); break;
    case "restart": if (inst) restartDialog([inst]); break;
    case "backup": if (inst) backupDialog([inst]); break;
    case "logs": if (inst) logDialog(inst); break;
    case "open-through": if (inst) openThrough(inst); break;
    case "open-close": {
      if (!inst || !(await confirmDialog(`Close ${inst.name} for everyone?`, `Everyone who has it open through ${brandHtml()} is disconnected right away. What they did not save there is lost.`, "Close all", true))) break;
      try { await api("DELETE", `/api/instances/${id}/open`); toast("Closed"); } catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "open-toggle": {
      if (!inst) break;
      const on = !inst.open.on;
      const g = S.groups.find((x) => x.id === inst.group);
      if (on && !(await confirmDialog(`Open ${inst.name} through ${brandName()}?`, `Everyone who may manage ${esc(inst.name)} in ${brandHtml()}${g && g.allow_open ? `, and ${esc(g.name)}'s people,` : ""} can then reach its Home Assistant from anywhere ${brandHtml()} can be reached. Home Assistant sees them come from the connector, so on the local network: users who may only log in locally can log in too.`, "Switch on"))) break;
      try { await api("PUT", `/api/instances/${id}/open`, { on }); toast(on ? "Switched on" : "Switched off"); } catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "copy-toggle": {
      if (!inst) break;
      const on = !inst.copy_backups;
      if (on && !(await confirmDialog(`Keep copies of ${inst.name}'s backups?`,
        `${brandHtml()} copies each new backup of ${esc(inst.name)}, starting with the newest one now, and keeps ${keepText(inst)}. A backup holds everything of that Home Assistant, including passwords: only people who may manage it can download the copies.${inst.copies_allowed ? "" : " " + esc(copiesHint(inst))}`, "Keep copies"))) break;
      try { await api("PUT", `/api/instances/${id}/copy-backups`, { on }); toast(on ? "Copies switched on" : named("Copies switched off. The copies HassFleet has stay.")); }
      catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "skip": {
      if (!inst || !inst.status) break;
      const ids = inst.status.updates.filter((u) => !u.can_install).map((u) => u.entity_id);
      const ok = await confirmDialog(`Skip ${ids.length === 1 ? "this update" : `${ids.length} updates`}?`,
        `Home Assistant hides ${ids.length === 1 ? "this version" : "these versions"} until a newer one comes out. You can still install ${ids.length === 1 ? "it" : "them"} on the device itself.`, "Skip");
      if (!ok) break;
      try { await api("POST", `/api/instances/${id}/skip`, { entity_ids: ids }); toast("Skipped. They come back when a newer version is out."); }
      catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "install": {
      if (!inst || !inst.status || S.starting[id]) break;
      const unpicked = S.pickedUpdates[id] || new Set();
      const ids = inst.status.updates.filter((u) => u.can_install && !u.in_progress && !unpicked.has(u.entity_id)).map((u) => u.entity_id);
      const names = inst.status.updates.filter((u) => ids.includes(u.entity_id)).map((u) => esc(u.title)).join(", ");
      const reboot = inst.status.updates.some((u) => ids.includes(u.entity_id) && (u.kind === "os" || u.kind === "core"));
      const backup = S.backupFirst && !denies(inst, "backup");
      const ok = await confirmDialog(`Update ${inst.name}?`,
        `${custName(inst) ? `Customer: ${esc(custName(inst))}. ` : ""}${names}.${backup ? " A backup is made first where possible." : denies(inst, "backup") ? " No backup is made first: backups are switched off in its connector." : ""}${reboot ? " Home Assistant restarts during this update." : ""}${reboot && inst.copying ? ` ${namedHtml(COPY_CUT)}` : ""}`, "Update");
      if (!ok) break;
      // The button says so at once: asking the home can take a moment.
      S.starting[id] = true;
      renderPage();
      try {
        S.startedHere.add(id);
        await api("POST", `/api/instances/${id}/install`, { entity_ids: ids, backup });
        toast(`Updating ${inst.name}…`);
      } catch (err) { S.startedHere.delete(id); toast(err.message); }
      await refreshAll();
      delete S.starting[id];
      renderPage();
      break;
    }
    case "row-menu": if (inst) rowMenu(inst, el); break;
  }
});

document.addEventListener("input", (e) => {
  const t = e.target;
  if (t.id === "gsearch") return searchResults();
  if (t.dataset.filter) { S.filters[t.dataset.filter] = t.value; renderPage(); return; }
  if (t.dataset.dfilter !== undefined) {
    // A search box in a dialog hides rows; what is ticked stays ticked.
    const q = t.value.trim().toLowerCase();
    $("#dlg-b").querySelectorAll("[data-name]").forEach((row) => { row.hidden = !row.dataset.name.includes(q); });
  }
  if (t.closest("#cust-form")) readCustomerForm();
  if (t.closest("#own-form")) readOwnForm();
  if (t.closest("#sso-form")) {
    readSSOForm();
    if (t.id === "so-base") $("#so-cb").textContent = callbackURL(t.value.trim());
  }
});

// Which folded parts are open, so a refresh leaves them that way.
document.addEventListener("toggle", (e) => {
  const d = e.target;
  if (d.dataset && d.dataset.key) S.open[d.open ? "add" : "delete"](d.dataset.key);
}, true);

document.addEventListener("submit", async (e) => {
  if (e.target.id === "nt-form") {
    e.preventDefault();
    try { await saveNotify(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "cust-form") {
    e.preventDefault();
    try { await saveCustomer(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "own-form") {
    e.preventDefault();
    try { await saveOwn(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "sso-form") {
    e.preventDefault();
    try { await saveSSO(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "gen-form") {
    e.preventDefault();
    try {
      const body = { public_address: S.settings.public_address, poll_seconds: +$("#ps").value, backup_days: +$("#bd").value, keep_copies: S.settings.keep_copies,
        homes_per_customer: +$("#hpc").value, direct_per_customer: +$("#dpc").value };
      if (!(await asked("Save settings", "Save", () => api("PUT", "/api/settings", body), "Confirm it's you."))) return;
      S.settings = await api("GET", "/api/settings");
      keptAsSaved(e.target);
      toast("Settings saved");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "set-form") {
    e.preventDefault();
    try {
      const body = { public_address: $("#pa").value, poll_seconds: S.settings.poll_seconds, backup_days: S.settings.backup_days, keep_copies: S.settings.keep_copies };
      if (!(await asked("Change the connector address", "Save", () => api("PUT", "/api/settings", body), "Connectors dial this address, so confirm it's you."))) return;
      S.settings = await api("GET", "/api/settings");
      keptAsSaved(e.target);
      toast("Settings saved");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "od-form") {
    e.preventDefault();
    try {
      const domain = $("#od").value;
      const tidy_cookies = $("#od-tidy").checked;
      const saved = await asked("Change the domain", "Save", () => api("PUT", "/api/settings/open", { domain, tidy_cookies }), "Homes are opened under this domain, so confirm it's you.");
      if (!saved) return;
      const r = saved.out;
      S.settings = await api("GET", "/api/settings");
      await loadInstances();
      renderPage();
      toast(r.domain ? "Saved. Test shows whether the domain leads here." : "Saved");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "bk-form") {
    e.preventDefault();
    const s = S.settings;
    const keep = +$("#kc").value;
    // A customer with a number of its own is not touched by this one.
    const own = (i) => (S.groups.find((g) => g.id === i.group) || {}).keep_copies;
    const drop = S.instances.reduce((n, i) => n + (own(i) ? 0 : copiesDropped(i.copies || [], keep)), 0);
    if (drop && !(await confirmDialog("Remove older copies?", `Keeping ${keep} per home removes ${drop} older cop${drop === 1 ? "y" : "ies"} now.`, "Remove", true))) return;
    try {
      const body = { public_address: s.public_address, poll_seconds: s.poll_seconds, backup_days: s.backup_days, keep_copies: keep,
        copy_gb_home: +$("#cgh").value, copy_gb_customer: +$("#cgc").value, encrypted_copies_only: $("#eco").checked };
      if (!(await asked("Save settings", "Save", () => api("PUT", "/api/settings", body), "Fewer copies to keep removes some for good. Confirm it's you."))) return;
      S.settings = await api("GET", "/api/settings");
      await loadInstances();
      toast("Settings saved");
      renderPage();
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "sb-form") {
    e.preventDefault();
    const pw = $("#sbp").value;
    if (pw !== $("#sbp2").value) { toast("The passwords do not match."); return; }
    try {
      if (!(await downloadSelfBackup(pw))) return;
      S.settings = await api("GET", "/api/settings");
      renderPage();
      toast("Downloaded. Keep the file and its password somewhere else than on this machine.");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "pw-form") {
    e.preventDefault();
    try {
      await api("POST", "/api/password", { current: $("#pc").value, code: $("#pk").value.trim(), new: $("#pn").value });
      toast("Password changed");
      $("#pc").value = ""; $("#pk").value = ""; $("#pn").value = "";
      S.security = await api("GET", "/api/security").catch(() => S.security);
      renderPage();
    } catch (err) { toast(err.message); }
  }
});

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && $(".popmenu")) return closeMenu(true);
  if (e.key === "Escape" && $("#dialog")) $("#dialog [data-close]")?.click();
  if (e.key === "Tab" && $("#dialog")) trapTab(e, $("#dialog"));
  if (e.target.id === "gsearch") {
    if (e.key === "Enter") $("#gresults a")?.click();
    if (e.key === "Escape") { e.target.value = ""; searchResults(); }
  }
});

window.addEventListener("hashchange", async () => {
  closeMenu();
  closeDialog(false); // a dialog belongs to the page it was opened on
  S.showAll = {};
  S.brandDraft = null;
  if (route() === "invite" || (S.me && !S.me.logged_in)) return render();
  // What was typed for one customer or page is not carried to the next.
  if (route() !== "customer") { S.custDraft = null; S.ownDraft = null; S.filters.customer = ""; }
  else if (S.custDraft && S.custDraft.id !== S.custId) { S.custDraft = null; S.filters.customer = ""; }
  if (S.ownDraft && S.ownDraft.id !== S.custId) S.ownDraft = null;
  await loadRouteData();
  if (S.me && S.me.logged_in && S.me.setup_done) {
    renderShell();
    if (S.jump && route() === "instance") jumpTo(S.jump);
    else window.scrollTo(0, 0);
    S.jump = "";
  }
});

document.addEventListener("input", (e) => {
  if (e.target.closest("#nt-form")) S.notifyDraft = readNotifyForm();
});
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-nt]");
  if (b && b.dataset.nt === "weekly") sendWeekly();
  else if (b) testNotify(b.dataset.nt === "test-ha" ? "ha" : "mail");
});
document.addEventListener("change", (e) => {
  if (e.target.closest("#nt-form")) {
    S.notifyDraft = readNotifyForm();
    if (e.target.id === "nhi") {
      S.notifyDraft.ha_service = "";
      if (e.target.value) loadNotifyServices(e.target.value); else renderPage();
    }
    if (["nha", "nml", "nwk", "nms", "nmh"].includes(e.target.id)) renderPage();
  }
  if (e.target.closest("#cust-form")) readCustomerForm();
  if (e.target.closest("#own-form")) {
    readOwnForm();
    if (e.target.id === "o-own") renderPage();
  }
  if (e.target.closest("#sso-form")) readSSOForm();
  if (e.target.name === "theme") setTheme(e.target.value);
  if (e.target.id === "f-cust") { S.cust = e.target.value; S.showAll = {}; renderPage(); }
});

// Keep the fleet fresh while the page is open.
// Every 15 seconds, or every 3 while an instance installs, restarts or backs up.
let lastPoll = Date.now();
setInterval(() => {
  if (document.hidden || !S.me || !S.me.logged_in || !S.me.setup_done) return;
  if ($("#dialog") || $(".popmenu") || $(".dd-open") || $(".plot.on") || document.activeElement?.closest("form")) return;
  if (Date.now() - lastPoll < (S.down ? 5000 : 15000) && (S.down || !S.instances.some((i) => i.restarting || i.backing_up || i.copying || installing(i)))) return;
  lastPoll = Date.now();
  refreshAll(true);
}, 3000);

async function boot() {
  themeColor();
  try {
    await loadMe();
    const sso = ssoResult();
    S.loginError = sso.error;
    if (S.me.logged_in && S.me.setup_done) {
      await loadInstances();
      await loadRouteData();
    }
    render();
    if (S.me.logged_in && S.me.setup_done) {
      if (sso.error) toast(sso.error);
      else if (sso.purpose === "link") toast(S.security && S.security.sso && S.security.sso.linked ? `${sentence(ssoLabel())} is connected to your account.` : "Not connected.");
      else if (sso.purpose === "confirm") toast("Confirmed. Now do that once more.");
      if (route() !== "invite") showWhatsNew();
    }
  } catch (err) {
    signedOut(`<div role="status"><h1>${err.unreachable ? `Cannot reach ${brandHtml()}` : "Something went wrong"}</h1><p class="lead">${err.unreachable ? "Retrying." : esc(err.message)}</p></div>`);
    if (err.unreachable) setTimeout(boot, 5000);
  }
}
boot();
